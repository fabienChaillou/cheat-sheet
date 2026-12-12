# Aide-mémoire SQL

Dec 12, 2026 · @fagood

## Requêtes de base

Une requête lit des colonnes d'une table, filtre les lignes, trie, puis limite le résultat.

```sql
SELECT DISTINCT nom, ville AS v
FROM clients
WHERE ville = 'Lyon'
  AND age BETWEEN 18 AND 65
  AND email LIKE '%@gmail.com'
  AND statut IN ('actif', 'vip')
  AND telephone IS NOT NULL
ORDER BY nom ASC, age DESC
LIMIT 10 OFFSET 20;   -- page 3 de 10 lignes
```

| Opérateur | Rôle | Exemple |
| --- | --- | --- |
| `=`, `<>` ou `!=` | Égal, différent | `prix <> 0` |
| `<`, `<=`, `>`, `>=` | Comparaison | `age >= 18` |
| `AND`, `OR`, `NOT` | Logique | `NOT (a OR b)` |
| `BETWEEN a AND b` | Intervalle inclusif | `date BETWEEN '2026-01-01' AND '2026-12-31'` |
| `IN (...)` | Appartenance à une liste | `pays IN ('FR', 'BE')` |
| `LIKE` | Motif : `%` = n caractères, `_` = 1 caractère | `nom LIKE 'Du_ont%'` |
| `ILIKE` | `LIKE` insensible à la casse (PostgreSQL) | `nom ILIKE 'dupont'` |
| `IS NULL`, `IS NOT NULL` | Test de NULL (jamais `= NULL`) | `fin IS NULL` |

Alias de table : `FROM commandes c` puis `c.id`. Combiner des résultats : `UNION` (sans doublons), `UNION ALL` (avec), `INTERSECT`, `EXCEPT`.

## Agrégation

`GROUP BY` regroupe les lignes ; `WHERE` filtre avant le regroupement, `HAVING` filtre après.

```sql
SELECT client_id,
       COUNT(*)            AS nb_commandes,
       COUNT(DISTINCT produit_id) AS nb_produits,
       SUM(montant)        AS total,
       AVG(montant)        AS panier_moyen,
       MIN(date_cmd), MAX(date_cmd)
FROM commandes
WHERE statut = 'payee'
GROUP BY client_id
HAVING SUM(montant) > 1000
ORDER BY total DESC;
```

- Toute colonne du `SELECT` doit être dans le `GROUP BY` ou dans un agrégat.
- `COUNT(*)` compte les lignes ; `COUNT(col)` ignore les NULL.
- Les agrégats ignorent les NULL ; `SUM` sur zéro ligne renvoie NULL : `COALESCE(SUM(x), 0)`.
- Agrégat conditionnel : `COUNT(*) FILTER (WHERE statut = 'ko')` (PostgreSQL, SQLite) ou `SUM(CASE WHEN statut = 'ko' THEN 1 ELSE 0 END)` (partout).
- Concaténer un groupe : `STRING_AGG(nom, ', ')` (PostgreSQL), `GROUP_CONCAT(nom)` (MySQL, SQLite).
- Sous-totaux : `GROUP BY ROLLUP (pays, ville)`.

## Jointures

Le type de jointure décide quelles lignes sans correspondance sont gardées.

| Jointure | Lignes gardées |
| --- | --- |
| `INNER JOIN` (ou `JOIN`) | Seulement celles qui correspondent des deux côtés |
| `LEFT JOIN` | Toutes celles de gauche ; NULL à droite si pas de correspondance |
| `RIGHT JOIN` | Toutes celles de droite ; NULL à gauche |
| `FULL OUTER JOIN` | Toutes, des deux côtés (pas en MySQL) |
| `CROSS JOIN` | Produit cartésien : chaque ligne × chaque ligne |

```sql
-- Clients et leurs commandes, y compris les clients sans commande
SELECT c.nom, o.id, o.montant
FROM clients c
LEFT JOIN commandes o ON o.client_id = c.id
                     AND o.statut = 'payee';   -- filtre dans le ON : garde les clients

-- Anti-jointure : clients sans aucune commande
SELECT c.*
FROM clients c
LEFT JOIN commandes o ON o.client_id = c.id
WHERE o.id IS NULL;

-- Auto-jointure : employé et son manager
SELECT e.nom, m.nom AS manager
FROM employes e
LEFT JOIN employes m ON m.id = e.manager_id;

-- Colonnes de même nom
SELECT * FROM a JOIN b USING (client_id);
```

Piège : une condition sur la table de droite placée dans le `WHERE` transforme un `LEFT JOIN` en `INNER JOIN`. Mets-la dans le `ON`.

## Sous-requêtes et CTE

Une CTE (`WITH`) nomme une sous-requête pour la réutiliser et rendre la requête lisible de haut en bas.

```sql
-- Sous-requête scalaire
SELECT nom, prix FROM produits
WHERE prix > (SELECT AVG(prix) FROM produits);

-- EXISTS (corrélée) : souvent plus sûr que IN
SELECT c.* FROM clients c
WHERE EXISTS (SELECT 1 FROM commandes o WHERE o.client_id = c.id);

-- Sous-requête dans le FROM (table dérivée)
SELECT AVG(total) FROM (
  SELECT client_id, SUM(montant) AS total FROM commandes GROUP BY client_id
) t;

-- CTE
WITH totaux AS (
  SELECT client_id, SUM(montant) AS total
  FROM commandes GROUP BY client_id
), gros AS (
  SELECT * FROM totaux WHERE total > 1000
)
SELECT c.nom, g.total
FROM gros g JOIN clients c ON c.id = g.client_id;

-- CTE récursive : hiérarchie sous le manager 1
WITH RECURSIVE equipe AS (
  SELECT id, nom, manager_id, 1 AS niveau FROM employes WHERE id = 1
  UNION ALL
  SELECT e.id, e.nom, e.manager_id, q.niveau + 1
  FROM employes e JOIN equipe q ON e.manager_id = q.id
)
SELECT * FROM equipe;
```

Piège : `NOT IN (sous-requête)` renvoie zéro ligne si la sous-requête contient un NULL. Préfère `NOT EXISTS`.

## Fonctions de fenêtrage

Une fonction de fenêtrage calcule sur un groupe de lignes sans les fusionner : chaque ligne reste dans le résultat.

```sql
SELECT client_id, date_cmd, montant,
  ROW_NUMBER() OVER (PARTITION BY client_id ORDER BY date_cmd)  AS n,
  RANK()       OVER (ORDER BY montant DESC)                     AS rang,
  SUM(montant) OVER (PARTITION BY client_id ORDER BY date_cmd)  AS cumul,
  AVG(montant) OVER (ORDER BY date_cmd
                     ROWS BETWEEN 6 PRECEDING AND CURRENT ROW) AS moy_7,
  LAG(montant)  OVER (PARTITION BY client_id ORDER BY date_cmd) AS precedent,
  montant * 100.0 / SUM(montant) OVER ()                        AS pct_total
FROM commandes;

-- Dernière commande de chaque client (top-N par groupe)
SELECT * FROM (
  SELECT o.*, ROW_NUMBER() OVER (PARTITION BY client_id ORDER BY date_cmd DESC) AS rn
  FROM commandes o
) t WHERE rn = 1;
```

| Fonction | Résultat |
| --- | --- |
| `ROW_NUMBER()` | 1, 2, 3, 4 (unique) |
| `RANK()` | 1, 2, 2, 4 (trous après égalité) |
| `DENSE_RANK()` | 1, 2, 2, 3 (sans trous) |
| `NTILE(4)` | Quartile 1 à 4 |
| `LAG(x, n)`, `LEAD(x, n)` | Valeur n lignes avant ou après |
| `FIRST_VALUE(x)`, `LAST_VALUE(x)` | Première ou dernière valeur du cadre |

Une fenêtre ne peut pas être filtrée dans le `WHERE` : passe par une sous-requête ou une CTE, comme ci-dessus.

## Modification des données

Toujours tester le `WHERE` avec un `SELECT` avant un `UPDATE` ou un `DELETE`, et travailler dans une transaction.

```sql
INSERT INTO clients (nom, ville) VALUES ('Dupont', 'Lyon'), ('Martin', 'Nice');
INSERT INTO archive (id, nom) SELECT id, nom FROM clients WHERE actif = false;
INSERT INTO clients (nom) VALUES ('Durand') RETURNING id;   -- PostgreSQL, SQLite

UPDATE produits SET prix = prix * 1.1, maj = CURRENT_TIMESTAMP
WHERE categorie = 'livres';

-- UPDATE avec jointure (PostgreSQL)
UPDATE commandes o SET statut = 'vip'
FROM clients c WHERE c.id = o.client_id AND c.vip;

DELETE FROM sessions WHERE expire < NOW();
TRUNCATE TABLE logs;   -- vide tout, rapide, sans WHERE
```

### Upsert (insérer ou mettre à jour)

```sql
-- PostgreSQL et SQLite
INSERT INTO stock (sku, qte) VALUES ('A1', 5)
ON CONFLICT (sku) DO UPDATE SET qte = stock.qte + EXCLUDED.qte;

-- MySQL
INSERT INTO stock (sku, qte) VALUES ('A1', 5)
ON DUPLICATE KEY UPDATE qte = qte + VALUES(qte);
```

### Transactions

```sql
BEGIN;
UPDATE comptes SET solde = solde - 100 WHERE id = 1;
SAVEPOINT avant_credit;
UPDATE comptes SET solde = solde + 100 WHERE id = 2;
-- ROLLBACK TO avant_credit;   en cas d'erreur partielle
COMMIT;   -- ou ROLLBACK; pour tout annuler
```

Verrouiller des lignes lues pour les modifier ensuite : `SELECT ... FOR UPDATE` (dans une transaction ; ajouter `SKIP LOCKED` pour une file de tâches).

## Structure : tables, contraintes, index

Les contraintes protègent les données ; les index accélèrent les lectures au prix d'écritures plus lentes.

```sql
CREATE TABLE IF NOT EXISTS commandes (
  id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,  -- MySQL : AUTO_INCREMENT
  client_id   BIGINT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  ref         VARCHAR(20) UNIQUE,
  montant     NUMERIC(10,2) NOT NULL CHECK (montant >= 0),
  statut      TEXT NOT NULL DEFAULT 'nouvelle',
  cree_le     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE commandes ADD COLUMN note TEXT;
ALTER TABLE commandes DROP COLUMN note;
ALTER TABLE commandes RENAME COLUMN ref TO reference;
ALTER TABLE commandes ADD CONSTRAINT uq_ref UNIQUE (reference);

CREATE INDEX idx_cmd_client_date ON commandes (client_id, cree_le DESC);
CREATE UNIQUE INDEX idx_email ON clients (LOWER(email));
CREATE INDEX idx_actives ON commandes (cree_le) WHERE statut <> 'archivee';  -- partiel

CREATE VIEW v_ca AS SELECT client_id, SUM(montant) AS ca FROM commandes GROUP BY client_id;

DROP TABLE IF EXISTS tmp;
```

| Type | Usage |
| --- | --- |
| `INTEGER`, `BIGINT` | Entiers, identifiants |
| `NUMERIC(p,s)` / `DECIMAL` | Montants exacts (jamais `FLOAT` pour de l'argent) |
| `VARCHAR(n)`, `TEXT` | Chaînes |
| `BOOLEAN` | Vrai / faux |
| `DATE`, `TIMESTAMP`, `TIMESTAMPTZ` | Dates ; préférer avec fuseau |
| `UUID` | Identifiant global |
| `JSONB` (PostgreSQL), `JSON` | Documents semi-structurés |

Index composite : il sert aux requêtes qui filtrent sur ses premières colonnes, dans l'ordre. `(client_id, cree_le)` aide `WHERE client_id = ?` mais pas `WHERE cree_le > ?` seul.

Lire le plan d'exécution : `EXPLAIN ANALYZE SELECT ...` (PostgreSQL), `EXPLAIN SELECT ...` (MySQL), `EXPLAIN QUERY PLAN SELECT ...` (SQLite).

## Fonctions utiles

Les noms varient selon le moteur ; la syntaxe PostgreSQL est donnée par défaut.

```sql
SELECT
  CASE WHEN montant >= 1000 THEN 'gros'
       WHEN montant >= 100  THEN 'moyen'
       ELSE 'petit' END                 AS taille,
  COALESCE(telephone, email, 'aucun')   AS contact,   -- 1re valeur non NULL
  NULLIF(quantite, 0)                   AS q,         -- NULL si 0 (évite /0)
  CAST(prix AS INTEGER), prix::text                   -- :: = PostgreSQL
FROM ...;
```

| Besoin | PostgreSQL | MySQL | SQLite |
| --- | --- | --- | --- |
| Concaténer | `a \|\| b`, `CONCAT(a, b)` | `CONCAT(a, b)` | `a \|\| b` |
| Longueur | `LENGTH(s)` | `CHAR_LENGTH(s)` | `LENGTH(s)` |
| Casse, espaces | `UPPER`, `LOWER`, `TRIM` | idem | idem |
| Sous-chaîne | `SUBSTRING(s FROM 1 FOR 3)` | `SUBSTRING(s, 1, 3)` | `SUBSTR(s, 1, 3)` |
| Remplacer | `REPLACE(s, 'a', 'b')` | idem | idem |
| Maintenant | `NOW()`, `CURRENT_DATE` | `NOW()`, `CURDATE()` | `datetime('now')`, `date('now')` |
| Ajouter une durée | `d + INTERVAL '7 days'` | `d + INTERVAL 7 DAY` | `date(d, '+7 days')` |
| Extraire | `EXTRACT(YEAR FROM d)` | `YEAR(d)` | `strftime('%Y', d)` |
| Tronquer au mois | `DATE_TRUNC('month', d)` | `DATE_FORMAT(d, '%Y-%m-01')` | `date(d, 'start of month')` |
| Formater | `TO_CHAR(d, 'DD/MM/YYYY')` | `DATE_FORMAT(d, '%d/%m/%Y')` | `strftime('%d/%m/%Y', d)` |
| Arrondir | `ROUND(x, 2)` | idem | idem |
| JSON | `doc->>'cle'` | `doc->>'$.cle'` | `doc->>'$.cle'` |

## Ordre d'exécution et pièges

SQL s'écrit en commençant par `SELECT` mais s'évalue dans cet ordre logique :

1. `FROM` et `JOIN`
2. `WHERE`
3. `GROUP BY`
4. `HAVING`
5. Fonctions de fenêtrage
6. `SELECT` (calcul des alias)
7. `DISTINCT`
8. `ORDER BY`
9. `LIMIT` / `OFFSET`

Conséquence : un alias du `SELECT` est inconnu dans le `WHERE`, mais utilisable dans le `ORDER BY`.

### Pièges courants

- `NULL = NULL` n'est pas vrai : utiliser `IS NULL`, ou `IS NOT DISTINCT FROM` pour comparer deux valeurs pouvant être NULL.
- `NOT IN` avec un NULL dans la liste renvoie zéro ligne.
- Division entière : `5 / 2` vaut 2 en PostgreSQL et SQLite ; écrire `5 / 2.0` ou `5 * 1.0 / 2`.
- Une jointure 1-N avant un `SUM` multiplie les montants : agréger dans une CTE avant de joindre.
- `ORDER BY` absent = ordre non garanti, même si le résultat semble trié.
- `OFFSET` élevé est lent : paginer par clé (`WHERE id > dernier_id ORDER BY id LIMIT 50`).
- Une fonction sur une colonne indexée (`WHERE YEAR(d) = 2026`) empêche l'index : écrire `WHERE d >= '2026-01-01' AND d < '2027-01-01'`.
- Jamais de concaténation de chaînes pour injecter des valeurs : requêtes paramétrées (`$1` en PostgreSQL, `?` en MySQL et SQLite).

### Différences entre moteurs

| Sujet | PostgreSQL | MySQL | SQLite |
| --- | --- | --- | --- |
| Auto-incrément | `GENERATED ... AS IDENTITY` | `AUTO_INCREMENT` | `INTEGER PRIMARY KEY` |
| Guillemets d'identifiant | `"nom"` | `` `nom` `` | `"nom"` |
| `FULL OUTER JOIN` | Oui | Non (`UNION` de LEFT et RIGHT) | Oui (3.39+) |
| `RETURNING` | Oui | Non (MariaDB oui) | Oui (3.35+) |
| Typage | Strict | Souple | Dynamique (`STRICT` optionnel) |
| Lister les tables | `\dt` (psql) | `SHOW TABLES;` | `.tables` |
| Décrire une table | `\d table` | `DESCRIBE table;` | `.schema table` |
