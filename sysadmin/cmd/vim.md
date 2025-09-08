# LINUX : L'édition avec Vi/Vim


<br>


* ouverture d'un fichier

```bash
vi toto
```

* mode ajout

```bash
a
```

* mode insertion

```bash
i
```

----------------------------------------------------------------

# LINUX : L'édition avec Vi/Vim

<br>

* mode visuel

```bash
ctrl + v
```

* mode normal

```bash
Esc
```

* enregistrer

```bash
:w
```

* enregistrer et quitter

```bash
:wq
:wq!
```

----------------------------------------------------------------

# LINUX : L'édition avec Vi/Vim

<br>

* première et dernière ligne (en mode normal)

```bash
gg
G
```

* la recherche de caractères

```bash
/
```

* la recherche d'une ligne

```bash
:<num_ligne>
```

----------------------------------------------------------------

# LINUX : L'édition avec Vi/Vim

<br>

* undo/redo

```bash
u
:undo
:redo
```

* copier/coller une ligne

```bash
yy
p
```

* copier coller plusieurs ligne

```bash
3yy
p
```

----------------------------------------------------------------

# LINUX : L'édition avec Vi/Vim

<br>

* copier/coller d'un numéro de ligne à un autre

```bash
:set number
11,35y
p
```

* supprimer des lignes

```bash
dd
10dd
```

* remplacer des caracères

```t
:s///g
:%s///g
```

