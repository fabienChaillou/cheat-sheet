Bien sûr ! Je peux te montrer un exemple simple en Python illustrant les **principes SOLID**, ce sont 5 principes pour écrire un code **modulaire**, **maintenable** et **facile à étendre**.

---

### Rappel rapide des principes SOLID

1. **S** - Single Responsibility Principle (SRP) : Une classe doit avoir une seule responsabilité.
2. **O** - Open/Closed Principle (OCP) : Le code doit être ouvert à l'extension, mais fermé à la modification.
3. **L** - Liskov Substitution Principle (LSP) : Les sous-classes doivent pouvoir remplacer leur classe mère sans problème.
4. **I** - Interface Segregation Principle (ISP) : Les clients ne doivent pas dépendre d'interfaces qu'ils n'utilisent pas.
5. **D** - Dependency Inversion Principle (DIP) : Les modules haut niveau ne doivent pas dépendre des modules bas niveau, mais d’abstractions.

---

### Exemple simple en Python — Gestion d’un système de notification

On veut envoyer des notifications par différents canaux (email, SMS).

#### Sans SOLID (code peu maintenable)

```python
class Notification:
    def send(self, message, channel):
        if channel == "email":
            print(f"Envoi email: {message}")
        elif channel == "sms":
            print(f"Envoi SMS: {message}")
```

* Problème : si on veut ajouter un nouveau canal, on doit modifier la classe.
* Pas de séparation claire des responsabilités.

---

#### Avec SOLID (exemple simple)

```python
from abc import ABC, abstractmethod

# 1. SRP : Chaque classe a une responsabilité unique
class NotificationSender(ABC):
    @abstractmethod
    def send(self, message: str):
        pass

# 3. LSP : Sous-classes peuvent remplacer la classe de base
class EmailSender(NotificationSender):
    def send(self, message: str):
        print(f"Envoi email: {message}")

class SMSSender(NotificationSender):
    def send(self, message: str):
        print(f"Envoi SMS: {message}")

# 5. DIP : La classe Notification dépend d'une abstraction (NotificationSender)
class Notification:
    def __init__(self, sender: NotificationSender):
        self.sender = sender

    def send(self, message: str):
        self.sender.send(message)

# Utilisation
email_notif = Notification(EmailSender())
sms_notif = Notification(SMSSender())

email_notif.send("Bonjour par email")
sms_notif.send("Bonjour par SMS")
```

---

### Explications :

* **SRP** : `EmailSender` et `SMSSender` ont chacun une responsabilité précise.
* **OCP** : Pour ajouter un nouveau canal (ex: push notification), on crée une nouvelle classe sans modifier l'existant.
* **LSP** : `EmailSender` et `SMSSender` peuvent remplacer `NotificationSender`.
* **ISP** : Chaque classe implémente une interface simple adaptée (ici `send`).
* **DIP** : `Notification` dépend de l’abstraction `NotificationSender` et non des implémentations concrètes.

---

## example plus detaillé

Avec plaisir ! Voici un exemple plus détaillé en Python qui applique les principes SOLID dans un contexte un peu plus réaliste : **gestion d’un système de paiement** avec plusieurs modes (carte bancaire, PayPal, Bitcoin).

---

# Exemple SOLID détaillé — Système de paiement

---

### 1. **Single Responsibility Principle (SRP)**

Chaque classe a UNE seule responsabilité.

---

### 2. **Open/Closed Principle (OCP)**

Le système est ouvert à l’extension (ajout d’un nouveau moyen de paiement) sans modifier le code existant.

---

### 3. **Liskov Substitution Principle (LSP)**

Les classes filles (modes de paiement) peuvent remplacer la classe de base sans casser le programme.

---

### 4. **Interface Segregation Principle (ISP)**

Chaque interface est simple et spécifique.

---

### 5. **Dependency Inversion Principle (DIP)**

Les classes dépendent d’abstractions, pas de classes concrètes.

---

## Code complet commenté

```python
from abc import ABC, abstractmethod

# --- Abstraction (interface) pour un mode de paiement ---
class PaymentMethod(ABC):
    @abstractmethod
    def pay(self, amount: float) -> bool:
        """Effectue un paiement et retourne True si succès."""
        pass

# --- Implémentations concrètes ---

class CreditCardPayment(PaymentMethod):
    def __init__(self, card_number: str):
        self.card_number = card_number
    
    def pay(self, amount: float) -> bool:
        print(f"Paiement de {amount}€ par carte {self.card_number}")
        # Logique paiement carte bancaire ici
        return True

class PayPalPayment(PaymentMethod):
    def __init__(self, email: str):
        self.email = email
    
    def pay(self, amount: float) -> bool:
        print(f"Paiement de {amount}€ via PayPal ({self.email})")
        # Logique PayPal ici
        return True

class BitcoinPayment(PaymentMethod):
    def __init__(self, wallet_address: str):
        self.wallet_address = wallet_address
    
    def pay(self, amount: float) -> bool:
        print(f"Paiement de {amount} BTC via Bitcoin wallet {self.wallet_address}")
        # Logique Bitcoin ici
        return True

# --- Service de gestion des paiements ---
class PaymentProcessor:
    def __init__(self, payment_method: PaymentMethod):
        self.payment_method = payment_method  # DIP : dépend d'une abstraction
    
    def process_payment(self, amount: float) -> bool:
        # Traitement commun avant paiement (ex: validation)
        if amount <= 0:
            print("Montant invalide.")
            return False
        # Appel du paiement via la méthode injectée
        return self.payment_method.pay(amount)

# --- Exemple d’utilisation ---

def main():
    # Paiement par carte bancaire
    credit_card = CreditCardPayment("1234-5678-9012-3456")
    processor = PaymentProcessor(credit_card)
    processor.process_payment(100.0)
    
    # Paiement via PayPal
    paypal = PayPalPayment("utilisateur@example.com")
    processor = PaymentProcessor(paypal)
    processor.process_payment(50.0)
    
    # Paiement Bitcoin
    bitcoin = BitcoinPayment("1A1zP1eP5QGefi2DMPTfTL5SLmv7DivfNa")
    processor = PaymentProcessor(bitcoin)
    processor.process_payment(0.005)

if __name__ == "__main__":
    main()
```

---

## Analyse détaillée des principes SOLID appliqués

| Principe | Où dans l’exemple ?                                                                                                                                                                                 | Explication                                                                            |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| **SRP**  | Chaque classe (`CreditCardPayment`, `PayPalPayment`, `BitcoinPayment`) fait qu’une chose : gérer un type de paiement spécifique. `PaymentProcessor` gère le processus de paiement, pas les détails. | Code clair, facile à modifier un mode sans impacter les autres.                        |
| **OCP**  | Ajouter un nouveau moyen de paiement ne nécessite pas de modifier `PaymentProcessor`. Il suffit de créer une nouvelle classe implémentant `PaymentMethod`.                                          | Extension facile sans casser le code existant.                                         |
| **LSP**  | Chaque `PaymentMethod` peut remplacer la classe abstraite sans problème (même interface, mêmes comportements attendus).                                                                             | Permet de substituer facilement les implémentations.                                   |
| **ISP**  | L’interface `PaymentMethod` est simple : juste une méthode `pay`. Les classes ne dépendent pas d’une interface trop large.                                                                          | Pas de méthodes inutiles dans les classes.                                             |
| **DIP**  | `PaymentProcessor` dépend d’une abstraction (`PaymentMethod`) et non d’une classe concrète.                                                                                                         | Permet d’injecter n’importe quel mode de paiement, facilite le test et la maintenance. |

---

## Ajout de tests unitaires
Top, je te prépare un exemple avec des **tests unitaires** en Python qui utilise les principes SOLID du dernier exemple, avec de la **mocking** pour tester la classe `PaymentProcessor` sans dépendre des implémentations concrètes.

---

# Tests unitaires avec mocks — Système de paiement SOLID

---

### Code de test avec `unittest` et `unittest.mock`

```python
import unittest
from unittest.mock import MagicMock

# On reprend la classe PaymentProcessor (issue du code précédent)

class PaymentProcessor:
    def __init__(self, payment_method):
        self.payment_method = payment_method
    
    def process_payment(self, amount: float) -> bool:
        if amount <= 0:
            print("Montant invalide.")
            return False
        return self.payment_method.pay(amount)


class TestPaymentProcessor(unittest.TestCase):

    def test_process_payment_success(self):
        # Création d'un mock pour la méthode de paiement
        mock_payment_method = MagicMock()
        mock_payment_method.pay.return_value = True
        
        processor = PaymentProcessor(mock_payment_method)
        
        # Appel avec un montant positif
        result = processor.process_payment(100)
        
        # Vérifie que pay a été appelé avec le bon montant
        mock_payment_method.pay.assert_called_once_with(100)
        
        # Le résultat doit être True (succès)
        self.assertTrue(result)

    def test_process_payment_failure_negative_amount(self):
        mock_payment_method = MagicMock()
        
        processor = PaymentProcessor(mock_payment_method)
        
        # Appel avec un montant négatif
        result = processor.process_payment(-10)
        
        # pay ne doit pas être appelé car montant invalide
        mock_payment_method.pay.assert_not_called()
        
        # Le résultat doit être False
        self.assertFalse(result)

    def test_process_payment_failure_zero_amount(self):
        mock_payment_method = MagicMock()
        
        processor = PaymentProcessor(mock_payment_method)
        
        # Appel avec zéro montant
        result = processor.process_payment(0)
        
        # pay ne doit pas être appelé
        mock_payment_method.pay.assert_not_called()
        
        # Le résultat doit être False
        self.assertFalse(result)


if __name__ == "__main__":
    unittest.main()
```

---

### Explications

* On **mocke** la dépendance `payment_method` pour isoler la classe `PaymentProcessor`.
* On teste que la méthode `pay` est appelée seulement pour un montant valide.
* On vérifie que pour un montant invalide (`<= 0`), la méthode `pay` **n’est pas appelée** et que le résultat est `False`.
* Cela suit bien le principe **DIP** car on peut injecter n’importe quelle implémentation (mock ici) sans modifier `PaymentProcessor`.

---
