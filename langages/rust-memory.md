20 sections. Voici ce que le document couvre, avec les points critiques à intégrer en priorité :

**Ce qui est radicalement différent de tout ce que vous connaissez :**

L'**ownership** est le concept à maîtriser en premier — chaque valeur a un propriétaire unique, et le compilateur libère la mémoire quand il sort de scope. Pas de GC, pas de `free()`, ça ne peut pas se tromper.

Le **borrow checker** enforces deux règles simples : soit N lecteurs (`&T`) soit 1 écrivain (`&mut T`), jamais les deux. C'est ce qui élimine les data races à la compilation.

**Ce qui ressemble à ce que vous connaissez mais est plus puissant :**
- `enum` avec données (somme algébrique) — bien plus riche que les enums Go/PHP/JS
- `Result<T,E>` avec l'opérateur `?` — gestion d'erreur propre sans exceptions ni `if err != nil`
- `trait` — comme les interfaces Go, mais avec génériques, implémentations par défaut, et types associés
- Les iterators sont lazy et zero-cost (monomorphisation — pas de vtable)

**L'ordre d'apprentissage recommandé :** ownership → borrowing → enums + pattern matching → traits → lifetimes (seulement quand le compilateur vous y oblige).

# Rust — Aperçu pour développeur senior (Go / PHP / JS / Python)

> Niveau : vous savez programmer. Ce document saute le "hello world" et va droit
> aux points qui font que Rust est fondamentalement différent de tout ce que vous connaissez.

---

## 1. Philosophie & ce qui rend Rust unique

Rust a un seul objectif : **performance de C/C++ + sécurité mémoire garantie à la compilation, sans GC**.

Le compilateur (`rustc`) refuse de compiler un programme qui pourrait avoir :
- un use-after-free
- un double-free
- un data race entre threads
- un null pointer dereference

Ce ne sont pas des warnings — ce sont des **erreurs de compilation**. C'est le trade-off : le compilateur est strict, mais en échange vous n'avez ni GC, ni crash mémoire en production.

Les trois piliers qui rendent cela possible :
- **Ownership** — chaque valeur a un unique propriétaire
- **Borrowing** — emprunter une valeur sans en prendre possession
- **Lifetimes** — le compilateur vérifie que les références restent valides

**vs Go** : Go a un GC, Rust n'en a pas. Rust est plus bas niveau, plus verbeux, mais sans pauses GC et avec des garanties plus fortes.
**vs Python/PHP/JS** : pas de runtime, pas de GC, pas d'interpréteur. Le binaire produit tourne directement sur le CPU.

---

## 2. Variables, types de base, mutabilité

```rust
// Les variables sont IMMUTABLES par défaut
let x = 42;
x = 43;        // ERREUR de compilation

// Mutable explicite
let mut y = 42;
y = 43;        // OK

// Shadowing — redéclarer avec le même nom (différent de mutation)
let s = "42";
let s = s.parse::<i32>().unwrap();   // s est maintenant un i32

// Constantes — évaluées à la compilation, pas de type inféré
const MAX_RETRY: u32 = 3;

// Types de base
let a: i8   = -128;     // entier signé 8 bits
let b: u8   = 255;      // entier non signé 8 bits
let c: i32  = 0;        // défaut pour les entiers
let d: i64  = 0;
let e: f32  = 3.14;
let f: f64  = 3.14;     // défaut pour les flottants
let g: bool = true;
let h: char = 'é';      // Unicode scalaire (4 bytes, pas 1)

// Inférence de type — très puissante
let v: Vec<i32> = Vec::new();
let v = Vec::<i32>::new();   // turbofish
let v = vec![1, 2, 3];      // inféré depuis le contenu
```

**vs Go** : même philosophie d'inférence, mais Rust est encore plus strict (pas de conversion implicite entre types numériques, même `i32` → `i64` est explicite).
**vs Python** : les types ne changent jamais. `let x = 42` — x sera toujours un entier.

---

## 3. Ownership — le concept central

### La règle

> Chaque valeur a **un seul propriétaire** à la fois.
> Quand le propriétaire sort de scope, la valeur est **libérée** (`drop`).

```rust
{
    let s = String::from("hello");   // s est propriétaire de la String
    // ... utilisation de s ...
}   // s sort de scope → String libérée automatiquement (pas de GC, pas de free())
```

### Move vs Copy

Quand vous assignez ou passez une valeur, elle est **déplacée** (move), pas copiée.

```rust
let s1 = String::from("hello");
let s2 = s1;         // s1 est DÉPLACÉE dans s2
println!("{}", s1);  // ERREUR — s1 n'est plus valide

// Les types qui implémentent Copy sont copiés (pas déplacés)
// Tous les scalaires : i32, f64, bool, char, tuples de Copy...
let x = 5;
let y = x;           // x est copié
println!("{}", x);   // OK — x existe toujours
```

Types `Copy` (copiés bit à bit, pas de heap) : `i8..i128`, `u8..u128`, `f32`, `f64`, `bool`, `char`, `()`, tuples/arrays de types `Copy`.

Types `non-Copy` (heap, ressources) : `String`, `Vec<T>`, `Box<T>`, `File`, tout ce qui gère une ressource.

```rust
// Clone — copie explicite (peut être coûteux)
let s1 = String::from("hello");
let s2 = s1.clone();   // copie profonde
println!("{} {}", s1, s2);   // les deux valides
```

**vs Go** : en Go, tout est copié par valeur (structs) ou partagé par pointeur. En Rust, le move est la sémantique par défaut pour les types non-Copy.

---

## 4. Borrowing & références

Plutôt que de transférer l'ownership, on peut **emprunter** une valeur via des références.

### Référence immuable `&T`

```rust
fn calculate_length(s: &String) -> usize {
    s.len()
}   // s n'est pas dropped — on n'en était pas propriétaire

let s = String::from("hello");
let len = calculate_length(&s);   // on passe une référence
println!("{} a {} caractères", s, len);   // s toujours valide
```

### Référence mutable `&mut T`

```rust
fn append(s: &mut String) {
    s.push_str(" world");
}

let mut s = String::from("hello");
append(&mut s);
println!("{}", s);   // "hello world"
```

### Les règles du borrow checker

À tout moment, pour une valeur donnée, vous pouvez avoir **soit** :
- **N** références immuables `&T` (lecture partagée)
- **1** référence mutable `&mut T` (écriture exclusive)

Jamais les deux en même temps. C'est ce qui élimine les data races à la compilation.

```rust
let mut s = String::from("hello");

let r1 = &s;
let r2 = &s;         // OK — deux lectures simultanées
println!("{} {}", r1, r2);
// r1 et r2 ne sont plus utilisées après ici

let r3 = &mut s;     // OK — plus aucun emprunt actif
r3.push_str("!");

// Contre-exemple invalide :
let r1 = &s;
let r2 = &mut s;     // ERREUR — r1 encore active
println!("{}", r1);
```

### Dangling references — impossible en Rust

```rust
fn dangle() -> &String {   // ERREUR de compilation
    let s = String::from("hello");
    &s   // s est droppée à la fin de la fonction, la référence serait invalide
}

// Solution : retourner la valeur (transfert d'ownership)
fn no_dangle() -> String {
    String::from("hello")
}
```

**vs Go** : en Go, vous pouvez renvoyer `&localVar` sans problème (le GC le garde en vie). En Rust c'est interdit — le compilateur vous force à réfléchir à qui possède la donnée.

---

## 5. Lifetimes

Quand le compilateur ne peut pas inférer combien de temps une référence est valide, vous devez l'annoter.

```rust
// Sans annotation — le compilateur ne sait pas quelle référence retourner
fn longest(x: &str, y: &str) -> &str {   // ERREUR
    if x.len() > y.len() { x } else { y }
}

// Avec lifetime — 'a signifie "la sortie vit au moins aussi longtemps que x et y"
fn longest<'a>(x: &'a str, y: &'a str) -> &'a str {
    if x.len() > y.len() { x } else { y }
}

let s1 = String::from("long string");
let result;
{
    let s2 = String::from("xy");
    result = longest(s1.as_str(), s2.as_str());
    println!("{}", result);   // OK — s2 encore valide ici
}
// println!("{}", result);   // ERREUR — s2 est droppée
```

### Lifetime dans les structs

```rust
// La struct ne peut pas outlive la référence qu'elle contient
struct Excerpt<'a> {
    part: &'a str,
}

let novel = String::from("Call me Ishmael. Some years ago...");
let first_sentence = novel.split('.').next().unwrap();
let excerpt = Excerpt { part: first_sentence };
// excerpt ne peut pas vivre plus longtemps que novel
```

### Elision — le compilateur infère souvent les lifetimes

```rust
// Ces deux signatures sont équivalentes :
fn first_word(s: &str) -> &str { ... }
fn first_word<'a>(s: &'a str) -> &'a str { ... }

// Règles d'élision (mémorisez-les pour lire le code des autres) :
// 1. Chaque paramètre &T reçoit sa propre lifetime
// 2. S'il n'y a qu'un paramètre de référence, sa lifetime est assignée à la sortie
// 3. Si un des paramètres est &self, sa lifetime est assignée à la sortie
```

> **Conseil** : au début, ignorez les lifetimes et laissez le compilateur vous dire quand en ajouter. Ne les anticipez pas.

---

## 6. Types composés

### Struct

```rust
#[derive(Debug, Clone, PartialEq)]
struct User {
    name:   String,
    email:  String,
    active: bool,
}

impl User {
    // Méthode associée (≈ constructeur statique)
    fn new(name: &str, email: &str) -> Self {
        Self {
            name:   name.to_string(),
            email:  email.to_string(),
            active: true,
        }
    }

    // Méthode d'instance
    fn deactivate(&mut self) {
        self.active = false;
    }

    // Méthode qui consomme self
    fn into_name(self) -> String {
        self.name   // self est déplacé, plus accessible après l'appel
    }
}

let mut user = User::new("Alice", "alice@example.com");
user.deactivate();
println!("{:?}", user);   // Debug formatting

// Spread syntax (struct update)
let user2 = User { name: "Bob".to_string(), ..user };
```

### Tuple struct

```rust
struct Meters(f64);
struct Seconds(f64);

fn speed(distance: Meters, time: Seconds) -> f64 {
    distance.0 / time.0
}

// Empêche de mélanger des f64 sémantiquement différents
speed(Seconds(10.0), Meters(100.0));   // ERREUR de compilation
```

### Enum — bien plus puissant qu'ailleurs

```rust
// Enum avec données — remplace les unions, les tagged unions, Option, Result
#[derive(Debug)]
enum Shape {
    Circle(f64),                    // rayon
    Rectangle(f64, f64),            // largeur, hauteur
    Triangle { base: f64, h: f64 }, // champs nommés
}

impl Shape {
    fn area(&self) -> f64 {
        match self {
            Shape::Circle(r)              => std::f64::consts::PI * r * r,
            Shape::Rectangle(w, h)        => w * h,
            Shape::Triangle { base, h }   => 0.5 * base * h,
        }
    }
}

let s = Shape::Circle(5.0);
println!("Aire : {:.2}", s.area());
```

**vs Go** : les enums Go ne portent pas de données. En Rust, c'est une somme algébrique — chaque variante peut avoir un type différent. Cela remplace les `interface{}` / `any` de Go dans de nombreux cas.

---

## 7. Option et Result — pas de null, pas d'exception

### `Option<T>` — valeur présente ou absente

```rust
// Pas de null en Rust. Une valeur optionnelle est Option<T>.
fn find_user(id: u32) -> Option<String> {
    if id == 1 { Some("Alice".to_string()) } else { None }
}

// Pattern matching exhaustif
match find_user(1) {
    Some(name) => println!("Trouvé : {}", name),
    None       => println!("Pas trouvé"),
}

// Méthodes utilitaires
let name = find_user(1).unwrap();                 // panic si None
let name = find_user(1).unwrap_or("default".to_string());
let name = find_user(1).unwrap_or_else(|| compute_default());
let name = find_user(1).expect("user 1 doit exister");   // panic avec message

// Transformer sans extraire
let len = find_user(1).map(|n| n.len());          // Option<usize>
let n   = find_user(1).filter(|n| n.starts_with("A"));
let n   = find_user(1).and_then(|n| find_role(&n)); // chaîner des Option
```

### `Result<T, E>` — succès ou erreur explicite

```rust
use std::num::ParseIntError;

fn parse_port(s: &str) -> Result<u16, ParseIntError> {
    s.parse::<u16>()
}

// Pattern matching
match parse_port("8080") {
    Ok(port)  => println!("Port : {}", port),
    Err(e)    => eprintln!("Erreur : {}", e),
}

// Opérateur ? — propagation d'erreur (≈ return Err(e))
fn run(s: &str) -> Result<(), Box<dyn std::error::Error>> {
    let port = s.parse::<u16>()?;   // retourne Err si échec
    println!("Port {}", port);
    Ok(())
}

// Combinateurs
let doubled = parse_port("42").map(|p| p * 2);
let port    = parse_port("abc").unwrap_or(8080);
let port    = parse_port("abc").unwrap_or_default();   // 0 pour u16
```

**vs Go** : `Result<T,E>` est l'équivalent de `(T, error)`, mais le compilateur force à le gérer (pas d'erreur silencieuse). `?` est l'équivalent élégant de `if err != nil { return err }`.
**vs Python/JS** : pas d'exceptions qui se propagent silencieusement. Les erreurs sont des valeurs explicites dans la signature.

---

## 8. Traits — le système de polymorphisme

Un trait ≈ interface Go, mais avec des génériques, des types associés et des implémentations par défaut.

```rust
trait Summary {
    fn summarize(&self) -> String;

    // Méthode par défaut
    fn preview(&self) -> String {
        format!("{}...", &self.summarize()[..50])
    }
}

struct Article { title: String, content: String }

impl Summary for Article {
    fn summarize(&self) -> String {
        format!("{}: {}", self.title, self.content)
    }
}

// Trait bounds — générique contraint
fn notify(item: &impl Summary) {           // syntaxe courte
    println!("{}", item.summarize());
}

fn notify<T: Summary>(item: &T) {         // syntaxe longue (équivalente)
    println!("{}", item.summarize());
}

fn notify<T: Summary + Clone>(item: &T) { // plusieurs traits
    ...
}

// Where clause — pour les signatures complexes
fn complex<T, U>(t: &T, u: &U) -> String
where
    T: Summary + Clone,
    U: Summary + std::fmt::Debug,
{
    ...
}
```

### Trait objects — dispatch dynamique

```rust
// Box<dyn Trait> — comme une interface Go, dispatch dynamique (vtable)
fn make_summary(items: &[Box<dyn Summary>]) {
    for item in items {
        println!("{}", item.summarize());
    }
}

let items: Vec<Box<dyn Summary>> = vec![
    Box::new(Article { title: "Rust".into(), content: "...".into() }),
];
```

### Traits importants de la stdlib

```rust
// Display — formatage pour l'utilisateur (println!("{}", ...))
use std::fmt;
impl fmt::Display for Point {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "({}, {})", self.x, self.y)
    }
}

// From / Into — conversions
impl From<&str> for MyType { fn from(s: &str) -> Self { ... } }
let x: MyType = "hello".into();

// Iterator — implémentez next(), obtenez map/filter/collect gratuitement
impl Iterator for Counter {
    type Item = u32;
    fn next(&mut self) -> Option<u32> { ... }
}

// Drop — destructeur (≈ defer Go, mais RAII)
impl Drop for Connection {
    fn drop(&mut self) {
        self.close();
    }
}

// Clone, Copy, Debug, PartialEq, Eq, Hash, Default — derivables
#[derive(Debug, Clone, PartialEq, Eq, Hash, Default)]
struct Config { ... }
```

---

## 9. Génériques

```rust
// Fonction générique
fn largest<T: PartialOrd>(list: &[T]) -> &T {
    let mut largest = &list[0];
    for item in list {
        if item > largest { largest = item; }
    }
    largest
}

// Struct générique
struct Pair<T> {
    first:  T,
    second: T,
}

impl<T: std::fmt::Display + PartialOrd> Pair<T> {
    fn cmp_display(&self) {
        if self.first >= self.second {
            println!("Le plus grand est {}", self.first);
        }
    }
}

// Type associé dans un trait (plus propre que les génériques pour le retour)
trait Container {
    type Item;
    fn first(&self) -> Option<&Self::Item>;
}

impl Container for Vec<i32> {
    type Item = i32;
    fn first(&self) -> Option<&i32> { self.get(0) }
}
```

**Monomorphisation** : Rust génère du code spécifique pour chaque type utilisé avec un générique. Zero-cost abstraction — pas de vtable, pas d'overhead à l'exécution.

---

## 10. Mémoire : heap, stack, ownership en pratique

### Stack vs Heap

```
Stack (frames d'appel, taille connue à la compilation)
┌─────────────────────────────────────┐
│  i32, f64, bool, char, [T; N]...    │
│  → allocation/libération O(1)        │
│  → accès très rapide (cache CPU)    │
└─────────────────────────────────────┘

Heap (taille dynamique, inconnue à la compilation)
┌─────────────────────────────────────┐
│  String, Vec<T>, Box<T>...          │
│  → allocation via l'allocateur      │
│  → libéré quand le owner est droppé │
└─────────────────────────────────────┘
```

```rust
// Sur la stack
let x: i32 = 42;         // 4 bytes sur la stack
let arr: [i32; 3] = [1, 2, 3];  // 12 bytes sur la stack

// Sur le heap
let s = String::from("hello");
// Stack: pointeur(8) + longueur(8) + capacité(8) = 24 bytes
// Heap: 5 bytes pour "hello"

// Box<T> — forcer le heap (utile pour les types récursifs)
let boxed: Box<i32> = Box::new(42);
// Stack: pointeur(8 bytes)
// Heap: 4 bytes pour le i32
```

### Types récursifs — nécessitent Box

```rust
// ERREUR — taille infinie à la compilation
enum List {
    Cons(i32, List),
    Nil,
}

// OK — Box a une taille connue (un pointeur)
enum List {
    Cons(i32, Box<List>),
    Nil,
}
```

### Smart pointers

```rust
// Box<T> — ownership unique sur le heap
let b = Box::new(5);

// Rc<T> — reference counting, ownership partagé (single-thread)
use std::rc::Rc;
let a = Rc::new(String::from("hello"));
let b = Rc::clone(&a);   // incrémente le compteur, ne clone pas la donnée
println!("{}", Rc::strong_count(&a));   // 2

// Arc<T> — Rc atomique, thread-safe
use std::sync::Arc;
let shared = Arc::new(vec![1, 2, 3]);
let clone  = Arc::clone(&shared);
std::thread::spawn(move || println!("{:?}", clone));

// RefCell<T> — borrow checking à l'exécution (single-thread)
use std::cell::RefCell;
let data = RefCell::new(vec![1, 2, 3]);
data.borrow_mut().push(4);   // panique si déjà emprunté mutablement
println!("{:?}", data.borrow());

// Mutex<T> — borrow checking à l'exécution, thread-safe
use std::sync::Mutex;
let m = Mutex::new(5);
{
    let mut val = m.lock().unwrap();
    *val += 1;
}   // lock libéré ici (RAII)

// Pattern courant : Arc<Mutex<T>>
let counter = Arc::new(Mutex::new(0));
let c = Arc::clone(&counter);
std::thread::spawn(move || {
    *c.lock().unwrap() += 1;
});
```

| Pointeur | Thread-safe | Mutable | Use case |
|----------|-------------|---------|----------|
| `Box<T>` | N/A | via `&mut` | Heap unique |
| `Rc<T>` | Non | via `RefCell` | Graphe, arbre (single-thread) |
| `Arc<T>` | Oui | via `Mutex` | Données partagées entre threads |
| `RefCell<T>` | Non | oui (runtime) | Mutabilité intérieure |
| `Mutex<T>` | Oui | oui (runtime) | Données partagées mutables |

---

## 11. Concurrence — fearless concurrency

Le borrow checker garantit l'absence de data races à la compilation.

### Threads

```rust
use std::thread;
use std::sync::{Arc, Mutex};

// Spawn basique — move closure (ownership transféré au thread)
let handle = thread::spawn(|| {
    println!("thread secondaire");
});
handle.join().unwrap();

// Partage de données
let counter = Arc::new(Mutex::new(0));
let mut handles = vec![];

for _ in 0..10 {
    let c = Arc::clone(&counter);
    handles.push(thread::spawn(move || {
        *c.lock().unwrap() += 1;
    }));
}
for h in handles { h.join().unwrap(); }
println!("{}", *counter.lock().unwrap());   // 10

// Channels — message passing (comme Go)
use std::sync::mpsc;   // multi-producer, single-consumer

let (tx, rx) = mpsc::channel();
let tx2 = tx.clone();  // plusieurs producteurs

thread::spawn(move || tx.send("hello").unwrap());
thread::spawn(move || tx2.send("world").unwrap());

for msg in rx { println!("{}", msg); }
```

### async/await — avec Tokio

Rust n'a pas de runtime async intégré. Tokio est le runtime de facto.

```rust
use tokio;

#[tokio::main]
async fn main() {
    let result = fetch_data().await;
    println!("{}", result);
}

async fn fetch_data() -> String {
    // reqwest = http client async
    reqwest::get("https://httpbin.org/get")
        .await
        .unwrap()
        .text()
        .await
        .unwrap()
}

// Concurrence async
use tokio::time::{sleep, Duration};

async fn task(id: u32) -> u32 {
    sleep(Duration::from_millis(100)).await;
    id * 2
}

#[tokio::main]
async fn main() {
    // Lancer plusieurs tâches en parallèle
    let (a, b, c) = tokio::join!(task(1), task(2), task(3));

    // Ou avec un vecteur
    let handles: Vec<_> = (0..10)
        .map(|i| tokio::spawn(task(i)))
        .collect();

    let results: Vec<u32> = futures::future::join_all(handles)
        .await
        .into_iter()
        .map(|r| r.unwrap())
        .collect();
}
```

**vs Go** : les goroutines sont plus légères à écrire (`go func()`). Rust async est plus explicite (`async fn` + `.await` + runtime externe) mais sans GC et avec des garanties supplémentaires.

---

## 12. Pattern matching — exhaustif et puissant

```rust
let x: i32 = 7;

match x {
    1          => println!("un"),
    2 | 3      => println!("deux ou trois"),
    4..=6      => println!("quatre à six"),
    n if n < 0 => println!("négatif : {}", n),
    _          => println!("autre"),
}

// Destructuring de struct
let Point { x, y } = point;

// Destructuring d'enum avec données
match msg {
    Message::Move { x, y }   => move_to(x, y),
    Message::Write(text)      => write(text),
    Message::ChangeColor(r, g, b) => change(r, g, b),
    Message::Quit             => quit(),
}

// if let — match sur un seul cas
if let Some(value) = find_user(1) {
    println!("{}", value);
}

// while let
while let Some(top) = stack.pop() {
    println!("{}", top);
}

// Nested patterns
match (x, y) {
    (0, 0)       => println!("origine"),
    (x, 0) | (0, x) => println!("sur un axe : {}", x),
    (x, y)       => println!("({}, {})", x, y),
}

// @ binding — capturer et tester
match x {
    n @ 1..=12 => println!("mois valide : {}", n),
    _          => println!("invalide"),
}
```

---

## 13. Iterators — zero-cost, paresseux

```rust
let v = vec![1, 2, 3, 4, 5];

// Lazy — rien n'est calculé jusqu'à la consommation
let sum: i32 = v.iter()
    .filter(|&&x| x % 2 == 0)
    .map(|&x| x * x)
    .sum();

// collect — matérialiser l'itérateur
let evens: Vec<i32> = v.iter()
    .filter(|&&x| x % 2 == 0)
    .copied()
    .collect();

// Différences iter / iter_mut / into_iter
v.iter()         // &T — lecture seule, v toujours valide après
v.iter_mut()     // &mut T — modification en place
v.into_iter()    // T — consomme v (move)

// Adaptateurs courants
(0..100).step_by(2)
        .take(5)
        .zip(["a", "b", "c", "d", "e"])
        .enumerate()
        .for_each(|(i, (n, s))| println!("{}: {} {}", i, n, s));

// flat_map
let words = vec!["hello world", "foo bar"];
let chars: Vec<&str> = words.iter()
    .flat_map(|s| s.split_whitespace())
    .collect();   // ["hello", "world", "foo", "bar"]

// fold — réduction générale
let product: i32 = (1..=5).fold(1, |acc, x| acc * x);   // 120

// Implémenter Iterator pour votre type
struct Countdown(u32);

impl Iterator for Countdown {
    type Item = u32;
    fn next(&mut self) -> Option<u32> {
        if self.0 == 0 { None }
        else { self.0 -= 1; Some(self.0 + 1) }
    }
}
```

---

## 14. Closures

```rust
// Syntaxe
let add = |a, b| a + b;
let verbose = |x: i32| -> i32 { x * 2 };

// Capture de l'environnement
let offset = 10;
let add_offset = |x| x + offset;   // capture offset par référence

// move — force la capture par valeur (nécessaire pour les threads)
let name = String::from("Alice");
let greet = move || println!("Bonjour {}", name);
// name est déplacé dans la closure, plus accessible ici

// Fn, FnMut, FnOnce — traits des closures
fn apply<F: Fn(i32) -> i32>(f: F, x: i32) -> i32 { f(x) }
fn apply_mut<F: FnMut() -> i32>(mut f: F) -> i32 { f() }
fn apply_once<F: FnOnce() -> String>(f: F) -> String { f() }

// Fn    : peut être appelée plusieurs fois, capture en &
// FnMut : peut être appelée plusieurs fois, capture en &mut
// FnOnce: ne peut être appelée qu'une fois (consomme les captures)
```

---

## 15. Gestion des erreurs — le bon pattern

```rust
// Définir ses propres erreurs avec thiserror
use thiserror::Error;

#[derive(Error, Debug)]
enum AppError {
    #[error("fichier non trouvé : {path}")]
    FileNotFound { path: String },

    #[error("erreur d'entrée/sortie")]
    Io(#[from] std::io::Error),

    #[error("JSON invalide")]
    Json(#[from] serde_json::Error),
}

// Utilisation de ? pour propager
fn load_config(path: &str) -> Result<Config, AppError> {
    let content = std::fs::read_to_string(path)?;   // io::Error → AppError::Io
    let config: Config = serde_json::from_str(&content)?;  // → AppError::Json
    Ok(config)
}

// anyhow — pour les applications (pas les librairies)
use anyhow::{Context, Result};

fn run() -> Result<()> {
    let content = std::fs::read_to_string("config.json")
        .context("impossible de lire config.json")?;
    Ok(())
}
```

---

## 16. Strings — `str` vs `String`

La distinction la plus confuse pour les nouveaux arrivants.

```rust
// &str — slice de string (référence vers des bytes UTF-8)
//   → taille connue à la compilation ou empruntée depuis un String
//   → immuable, pas de heap ownership
let s1: &str = "hello";        // stocké dans le binaire (static)
let s2: &str = &my_string;     // emprunt d'un String

// String — chaîne possédée, modifiable, sur le heap
let mut s: String = String::from("hello");
s.push_str(" world");
s.push('!');

// Conversions
let s: String = "hello".to_string();
let s: String = "hello".to_owned();
let s: &str   = &my_string;          // deref coercion
let s: &str   = my_string.as_str();

// Utiliser &str comme paramètre — accepte String et &str
fn greet(name: &str) { println!("Hello {}", name); }
greet("Alice");                         // &str littéral
greet(&String::from("Bob"));           // &String → &str (coercion)

// Formatage
let s = format!("{} + {} = {}", 1, 2, 3);
let s = format!("{value:.2}", value = 3.14159);

// Manipulation
"hello world".split_whitespace().collect::<Vec<_>>();
"  trim  ".trim();
"hello".contains("ell");
"hello".replace("l", "r");           // "herro"
"a,b,c".split(',').collect::<Vec<_>>();
```

---

## 17. Tooling

```bash
# Installer Rust
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh

# Cargo — gestionnaire de paquets + build system (tout-en-un)
cargo new my-project          # nouveau binaire
cargo new --lib my-lib        # nouvelle librairie
cargo build                   # compile (debug)
cargo build --release         # compile (optimisé)
cargo run                     # compile + exécute
cargo test                    # lance les tests
cargo doc --open              # génère et ouvre la doc
cargo fmt                     # formate le code (rustfmt)
cargo clippy                  # linter (très bon)
cargo add tokio               # ajoute une dépendance

# Cargo.toml — équivalent go.mod / package.json
[package]
name    = "my-project"
version = "0.1.0"
edition = "2021"

[dependencies]
tokio     = { version = "1", features = ["full"] }
serde     = { version = "1", features = ["derive"] }
serde_json = "1"
anyhow    = "1"
thiserror = "1"

[dev-dependencies]
criterion = "0.5"   # benchmarks
```

### Tests intégrés

```rust
// Tests unitaires dans le même fichier
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_add() {
        assert_eq!(add(2, 3), 5);
    }

    #[test]
    #[should_panic(expected = "division by zero")]
    fn test_divide_zero() {
        divide(1, 0);
    }

    #[test]
    fn test_result() -> Result<(), String> {
        let n = "42".parse::<i32>().map_err(|e| e.to_string())?;
        assert_eq!(n, 42);
        Ok(())
    }
}

// Tests d'intégration dans tests/
// tests/integration_test.rs
use my_lib::add;

#[test]
fn test_public_api() {
    assert_eq!(add(1, 1), 2);
}
```

---

## 18. Pièges courants pour les arrivants d'autres langages

### `clone()` abusif au début

```rust
// Reflexe débutant : cloner partout pour satisfaire le borrow checker
let s = some_string.clone();   // coûteux, souvent inutile

// Solution : utiliser des références
fn process(s: &str) { ... }    // pas besoin de clone
```

### Confondre `==` et `eq()` pour les floats

```rust
0.1 + 0.2 == 0.3    // false (IEEE 754, comme partout)
(0.1_f64 + 0.2 - 0.3).abs() < f64::EPSILON   // true
```

### Indexation de String — panique sur les multi-bytes

```rust
let s = String::from("héllo");
s[0]          // ERREUR de compilation — pas d'indexation directe
s.chars().nth(0)       // Some('h')
s.as_bytes()[0]        // 104 (byte, pas char)

// Itérer correctement
for c in s.chars() { println!("{}", c); }
```

### Move dans une boucle

```rust
let s = String::from("hello");
for _ in 0..3 {
    println!("{}", s);   // OK — s emprunté
    let _moved = s;      // ERREUR à la deuxième itération
}
```

### `unwrap()` en production

```rust
// Acceptable pour les prototypes
let val = risky().unwrap();

// En production : gérer explicitement
let val = risky().unwrap_or_default();
let val = risky().expect("context clair sur pourquoi ça ne devrait pas échouer");
let val = risky()?;   // propager si dans un Result
```

### Integer overflow — debug vs release

```rust
// En mode debug : panic sur overflow (pratique pour détecter les bugs)
let x: u8 = 255;
let y = x + 1;   // panic en debug, wrapping en release

// Explicite et portable
let y = x.wrapping_add(1);     // wrap toujours
let y = x.checked_add(1);      // Option<u8>
let y = x.saturating_add(1);   // plafonne à 255
```

---

## 19. Sérialisation avec Serde

Serde est la librairie de sérialisation standard de l'écosystème Rust.

```rust
use serde::{Deserialize, Serialize};

#[derive(Serialize, Deserialize, Debug)]
struct Config {
    host:    String,
    port:    u16,
    tags:    Vec<String>,
    timeout: Option<u64>,
}

// JSON
let config = Config {
    host:    "localhost".to_string(),
    port:    8080,
    tags:    vec!["prod".to_string()],
    timeout: Some(30),
};

let json = serde_json::to_string_pretty(&config)?;
let parsed: Config = serde_json::from_str(&json)?;

// Personnalisation
#[derive(Serialize, Deserialize)]
struct User {
    #[serde(rename = "user_name")]
    name: String,

    #[serde(skip_serializing_if = "Option::is_none")]
    email: Option<String>,

    #[serde(default)]
    active: bool,
}
```

---

## 20. Références rapides

| Besoin | Crate recommandée |
|--------|-------------------|
| HTTP client | `reqwest` |
| HTTP server / API REST | `axum` ou `actix-web` |
| Async runtime | `tokio` |
| Sérialisation | `serde` + `serde_json` |
| Gestion d'erreurs (app) | `anyhow` |
| Gestion d'erreurs (lib) | `thiserror` |
| ORM | `sqlx` (async) ou `diesel` |
| CLI | `clap` |
| Logging | `tracing` |
| Benchmarks | `criterion` |
| Date/heure | `chrono` ou `time` |
| Regex | `regex` |
| UUID | `uuid` |
| Variables d'env | `dotenvy` |
| Config | `config` |

### Ressources pour aller plus loin

- **The Book** : [doc.rust-lang.org/book](https://doc.rust-lang.org/book) — la référence officielle, excellente
- **Rustlings** : exercices interactifs pour apprendre l'ownership
- **Rust by Example** : [doc.rust-lang.org/rust-by-example](https://doc.rust-lang.org/rust-by-example)
- **docs.rs** : documentation de toutes les crates

---

*Document généré pour Rust Edition 2021 (rustc 1.78+).*

---

## Design Pattern de Gof


Les 23 patterns GoF sont ajoutés en section 20, organisés en trois familles. Ce qui est intéressant à noter par rapport aux autres langages :

**Patterns qui deviennent triviaux en Rust :**
- **Prototype** → `#[derive(Clone)]`, c'est littéralement une annotation
- **Iterator** → `impl Iterator for T`, vous obtenez toute la chaîne (`map`, `filter`, `collect`…) gratuitement
- **Memento** → `.clone()` de la struct d'état, rien de plus
- **Strategy** → une closure `impl Fn(...)` suffit dans la plupart des cas

**Patterns qui changent de forme :**
- **State** → en Rust idiomatique, c'est un `enum` + `match` exhaustif, pas une hiérarchie de classes. Le compilateur garantit que tous les états sont gérés.
- **Visitor** → remplacé par `match` sur un `enum` récursif (voir l'exemple de l'interpréteur d'expressions)
- **Decorator** → en Rust on préfère `struct Deco<T: Trait>(T)` avec des génériques — zéro overhead grâce à la monomorphisation

**Patterns qui restent complexes :**
- **Chain of Responsibility** et **Command** avec undo nécessitent de jongler avec les lifetimes et les `Box<dyn Trait>`
- **Singleton** : fonctionne mais est souvent signe d'une mauvaise architecture en Rust — l'injection de dépendances explicite est préférée


---

## 20. Design Patterns GoF en Rust

> Rust change la façon d'implémenter certains patterns.
> L'ownership, les traits et les enums rendent certains patterns triviaux,
> d'autres inutiles, et quelques-uns délicats. Chaque exemple est minimal et compilable.

---

### Creational patterns

#### Singleton

En Rust, un singleton global mutable passe par `OnceLock` (stdlib, thread-safe).

```rust
use std::sync::{Mutex, OnceLock};

struct Config {
    debug: bool,
}

static INSTANCE: OnceLock<Mutex<Config>> = OnceLock::new();

fn get_config() -> &'static Mutex<Config> {
    INSTANCE.get_or_init(|| Mutex::new(Config { debug: false }))
}

fn main() {
    get_config().lock().unwrap().debug = true;
    println!("{}", get_config().lock().unwrap().debug); // true
}
```

> Note : les singletons sont rares en Rust idiomatique. Préférez passer vos dépendances
> explicitement (injection de dépendances via les paramètres de fonction).

---

#### Factory Method

Le trait sert de "fabrique abstraite". Chaque implémentation est une fabrique concrète.

```rust
trait Button {
    fn render(&self);
}

struct WindowsButton;
struct MacButton;

impl Button for WindowsButton {
    fn render(&self) { println!("Bouton Windows"); }
}
impl Button for MacButton {
    fn render(&self) { println!("Bouton Mac"); }
}

// La factory method — retourne un trait object
fn create_button(os: &str) -> Box<dyn Button> {
    match os {
        "windows" => Box::new(WindowsButton),
        _         => Box::new(MacButton),
    }
}

fn main() {
    let btn = create_button("windows");
    btn.render(); // "Bouton Windows"
}
```

---

#### Abstract Factory

Famille de fabriques. Chaque famille produit des objets cohérents entre eux.

```rust
trait Button  { fn render(&self); }
trait Checkbox { fn toggle(&self); }

// Familles concrètes
struct WinButton;  impl Button  for WinButton  { fn render(&self)  { println!("Win Button");  } }
struct WinCheck;   impl Checkbox for WinCheck   { fn toggle(&self)  { println!("Win Check");   } }
struct MacButton;  impl Button  for MacButton  { fn render(&self)  { println!("Mac Button");  } }
struct MacCheck;   impl Checkbox for MacCheck   { fn toggle(&self)  { println!("Mac Check");   } }

// Abstract factory
trait GUIFactory {
    fn create_button(&self)   -> Box<dyn Button>;
    fn create_checkbox(&self) -> Box<dyn Checkbox>;
}

struct WinFactory;
impl GUIFactory for WinFactory {
    fn create_button(&self)   -> Box<dyn Button>   { Box::new(WinButton) }
    fn create_checkbox(&self) -> Box<dyn Checkbox> { Box::new(WinCheck)  }
}

struct MacFactory;
impl GUIFactory for MacFactory {
    fn create_button(&self)   -> Box<dyn Button>   { Box::new(MacButton) }
    fn create_checkbox(&self) -> Box<dyn Checkbox> { Box::new(MacCheck)  }
}

fn render_ui(factory: &dyn GUIFactory) {
    factory.create_button().render();
    factory.create_checkbox().toggle();
}

fn main() {
    render_ui(&WinFactory);
    render_ui(&MacFactory);
}
```

---

#### Builder

Idiomatique en Rust — très courant dans les crates populaires (`tokio`, `reqwest`…).

```rust
#[derive(Debug)]
struct Request {
    url:     String,
    timeout: u32,
    headers: Vec<(String, String)>,
}

#[derive(Default)]
struct RequestBuilder {
    url:     String,
    timeout: u32,
    headers: Vec<(String, String)>,
}

impl RequestBuilder {
    fn url(mut self, url: &str) -> Self {
        self.url = url.to_string(); self
    }
    fn timeout(mut self, secs: u32) -> Self {
        self.timeout = secs; self
    }
    fn header(mut self, key: &str, val: &str) -> Self {
        self.headers.push((key.to_string(), val.to_string())); self
    }
    fn build(self) -> Result<Request, &'static str> {
        if self.url.is_empty() { return Err("URL requise"); }
        Ok(Request { url: self.url, timeout: self.timeout, headers: self.headers })
    }
}

fn main() {
    let req = RequestBuilder::default()
        .url("https://example.com")
        .timeout(30)
        .header("Accept", "application/json")
        .build()
        .unwrap();

    println!("{:?}", req);
}
```

---

#### Prototype

En Rust, le trait `Clone` est le prototype natif.

```rust
#[derive(Clone, Debug)]
struct Enemy {
    name:   String,
    hp:     u32,
    damage: u32,
}

impl Enemy {
    fn new(name: &str, hp: u32, damage: u32) -> Self {
        Self { name: name.to_string(), hp, damage }
    }
}

fn main() {
    let prototype = Enemy::new("Goblin", 100, 15);

    // Cloner + personnaliser — pattern Prototype
    let mut elite = prototype.clone();
    elite.name   = "Elite Goblin".to_string();
    elite.hp     = 250;
    elite.damage = 30;

    println!("{:?}", prototype); // Goblin inchangé
    println!("{:?}", elite);
}
```

---

### Structural patterns

#### Adapter

Wrapper qui adapte une interface existante à une interface attendue.

```rust
// Interface attendue par notre code
trait Logger {
    fn log(&self, msg: &str);
}

// Librairie externe avec une interface différente
struct LegacyLogger;
impl LegacyLogger {
    fn write_entry(&self, text: &str) {
        println!("[LEGACY] {}", text);
    }
}

// Adapter
struct LoggerAdapter(LegacyLogger);

impl Logger for LoggerAdapter {
    fn log(&self, msg: &str) {
        self.0.write_entry(msg); // délègue en adaptant
    }
}

fn do_work(logger: &dyn Logger) {
    logger.log("travail effectué");
}

fn main() {
    let adapter = LoggerAdapter(LegacyLogger);
    do_work(&adapter);
}
```

---

#### Bridge

Sépare l'abstraction de son implémentation — toutes deux peuvent évoluer indépendamment.

```rust
// Implémentation (le "côté bas niveau")
trait Renderer {
    fn render_circle(&self, radius: f32);
}

struct RasterRenderer;
impl Renderer for RasterRenderer {
    fn render_circle(&self, r: f32) { println!("Raster cercle r={}", r); }
}

struct VectorRenderer;
impl Renderer for VectorRenderer {
    fn render_circle(&self, r: f32) { println!("Vector cercle r={}", r); }
}

// Abstraction (le "côté haut niveau") — possède le renderer par référence
struct Circle<'a> {
    renderer: &'a dyn Renderer,
    radius:   f32,
}

impl<'a> Circle<'a> {
    fn new(renderer: &'a dyn Renderer, radius: f32) -> Self {
        Self { renderer, radius }
    }
    fn draw(&self)  { self.renderer.render_circle(self.radius); }
    fn resize(&mut self, factor: f32) { self.radius *= factor; }
}

fn main() {
    let r = VectorRenderer;
    let mut c = Circle::new(&r, 5.0);
    c.draw();
    c.resize(2.0);
    c.draw();
}
```

---

#### Composite

Structure arborescente où les nœuds et les feuilles partagent la même interface.
En Rust, le recours à `Box<dyn Trait>` est naturel ici.

```rust
trait Component {
    fn name(&self) -> &str;
    fn size(&self) -> u64;
    fn display(&self, indent: usize);
}

// Feuille
struct File { name: String, size: u64 }
impl Component for File {
    fn name(&self) -> &str { &self.name }
    fn size(&self) -> u64  { self.size  }
    fn display(&self, indent: usize) {
        println!("{}{} ({}o)", " ".repeat(indent), self.name, self.size);
    }
}

// Nœud composite
struct Directory {
    name:     String,
    children: Vec<Box<dyn Component>>,
}
impl Directory {
    fn new(name: &str) -> Self { Self { name: name.to_string(), children: vec![] } }
    fn add(&mut self, c: impl Component + 'static) { self.children.push(Box::new(c)); }
}
impl Component for Directory {
    fn name(&self) -> &str { &self.name }
    fn size(&self) -> u64  { self.children.iter().map(|c| c.size()).sum() }
    fn display(&self, indent: usize) {
        println!("{}{}/  ({}o)", " ".repeat(indent), self.name, self.size());
        for child in &self.children { child.display(indent + 2); }
    }
}

fn main() {
    let mut root = Directory::new("root");
    root.add(File { name: "readme.md".into(), size: 1024 });
    let mut src = Directory::new("src");
    src.add(File { name: "main.rs".into(), size: 512 });
    src.add(File { name: "lib.rs".into(),  size: 256 });
    root.add(src);
    root.display(0);
}
```

---

#### Decorator

Envelopper dynamiquement des comportements. En Rust, on préfère souvent les génériques
à la composition de `Box<dyn>` pour éviter l'overhead.

```rust
trait TextTransform {
    fn transform(&self, input: &str) -> String;
}

struct PlainText;
impl TextTransform for PlainText {
    fn transform(&self, input: &str) -> String { input.to_string() }
}

// Décorateur Upper
struct UpperDecorator<T: TextTransform>(T);
impl<T: TextTransform> TextTransform for UpperDecorator<T> {
    fn transform(&self, input: &str) -> String {
        self.0.transform(input).to_uppercase()
    }
}

// Décorateur Trim
struct TrimDecorator<T: TextTransform>(T);
impl<T: TextTransform> TextTransform for TrimDecorator<T> {
    fn transform(&self, input: &str) -> String {
        self.0.transform(input).trim().to_string()
    }
}

fn main() {
    // Composition à la compilation — zero overhead (monomorphisation)
    let pipeline = UpperDecorator(TrimDecorator(PlainText));
    println!("{}", pipeline.transform("  hello world  ")); // "HELLO WORLD"
}
```

---

#### Facade

Interface simplifiée devant un sous-système complexe.

```rust
struct CpuSubsystem;
impl CpuSubsystem {
    fn freeze(&self)         { println!("CPU: freeze"); }
    fn jump(&self, pos: u64) { println!("CPU: jump to {}", pos); }
    fn execute(&self)        { println!("CPU: execute"); }
}

struct MemorySubsystem;
impl MemorySubsystem {
    fn load(&self, pos: u64, data: &[u8]) {
        println!("MEM: load {} bytes at {}", data.len(), pos);
    }
}

struct DiskSubsystem;
impl DiskSubsystem {
    fn read(&self, sector: u64) -> Vec<u8> {
        println!("DISK: read sector {}", sector);
        vec![0u8; 512]
    }
}

// Façade
struct ComputerFacade {
    cpu:    CpuSubsystem,
    memory: MemorySubsystem,
    disk:   DiskSubsystem,
}

impl ComputerFacade {
    fn new() -> Self {
        Self { cpu: CpuSubsystem, memory: MemorySubsystem, disk: DiskSubsystem }
    }

    fn start(&self) {
        self.cpu.freeze();
        let data = self.disk.read(0);
        self.memory.load(0, &data);
        self.cpu.jump(0);
        self.cpu.execute();
    }
}

fn main() {
    ComputerFacade::new().start();
}
```

---

#### Flyweight

Partager des données immuables entre de nombreux objets. En Rust, `Arc<T>` est l'outil naturel.

```rust
use std::collections::HashMap;
use std::sync::Arc;

// Données partagées immuables (la partie "flyweight")
#[derive(Debug)]
struct TreeType {
    name:    String,
    color:   String,
    texture: String,
}

// La "forêt" — chaque arbre pointe vers un TreeType partagé
struct Tree {
    x:         i32,
    y:         i32,
    tree_type: Arc<TreeType>,  // partagé, pas cloné
}

struct Forest {
    trees:      Vec<Tree>,
    type_cache: HashMap<String, Arc<TreeType>>,
}

impl Forest {
    fn new() -> Self { Self { trees: vec![], type_cache: HashMap::new() } }

    fn plant(&mut self, x: i32, y: i32, name: &str, color: &str, texture: &str) {
        let tree_type = self.type_cache
            .entry(name.to_string())
            .or_insert_with(|| Arc::new(TreeType {
                name:    name.to_string(),
                color:   color.to_string(),
                texture: texture.to_string(),
            }));
        self.trees.push(Tree { x, y, tree_type: Arc::clone(tree_type) });
    }
}

fn main() {
    let mut forest = Forest::new();
    for i in 0..1000 { forest.plant(i, i * 2, "Pine", "green", "rough"); }
    // 1000 arbres, mais un seul TreeType alloué
    println!("{} arbres, {} types", forest.trees.len(), forest.type_cache.len());
}
```

---

#### Proxy

Contrôle d'accès, lazy loading ou logging devant un objet.

```rust
trait DataLoader {
    fn load(&mut self) -> &str;
}

// Sujet réel — chargement coûteux
struct RealLoader { data: Option<String> }
impl DataLoader for RealLoader {
    fn load(&mut self) -> &str {
        if self.data.is_none() {
            println!("Chargement depuis le disque...");
            self.data = Some("données chargées".to_string());
        }
        self.data.as_deref().unwrap()
    }
}

// Proxy — lazy + contrôle d'accès
struct ProxyLoader {
    inner:      RealLoader,
    authorized: bool,
}

impl DataLoader for ProxyLoader {
    fn load(&mut self) -> &str {
        if !self.authorized {
            panic!("Accès refusé");
        }
        self.inner.load()   // délègue au vrai loader (lazy)
    }
}

fn main() {
    let mut proxy = ProxyLoader {
        inner:      RealLoader { data: None },
        authorized: true,
    };
    println!("{}", proxy.load()); // "Chargement..." puis "données chargées"
    println!("{}", proxy.load()); // Directement "données chargées" (cached)
}
```

---

### Behavioral patterns

#### Chain of Responsibility

Passer une requête le long d'une chaîne de handlers jusqu'à ce que l'un la traite.

```rust
#[derive(Debug, PartialEq, PartialOrd)]
enum LogLevel { Debug, Info, Warn, Error }

trait Handler {
    fn handle(&self, level: &LogLevel, msg: &str);
    fn set_next(&mut self, next: Box<dyn Handler>);
}

struct ConsoleHandler { level: LogLevel, next: Option<Box<dyn Handler>> }
impl Handler for ConsoleHandler {
    fn handle(&self, level: &LogLevel, msg: &str) {
        if level >= &self.level {
            println!("[CONSOLE {:?}] {}", level, msg);
        }
        if let Some(n) = &self.next { n.handle(level, msg); }
    }
    fn set_next(&mut self, next: Box<dyn Handler>) { self.next = Some(next); }
}

struct FileHandler { level: LogLevel, next: Option<Box<dyn Handler>> }
impl Handler for FileHandler {
    fn handle(&self, level: &LogLevel, msg: &str) {
        if level >= &self.level {
            println!("[FILE {:?}] {}", level, msg);
        }
        if let Some(n) = &self.next { n.handle(level, msg); }
    }
    fn set_next(&mut self, next: Box<dyn Handler>) { self.next = Some(next); }
}

fn main() {
    let file    = FileHandler    { level: LogLevel::Warn,  next: None };
    let console = ConsoleHandler { level: LogLevel::Debug, next: Some(Box::new(file)) };
    console.handle(&LogLevel::Warn,  "quelque chose cloche");  // Console + File
    console.handle(&LogLevel::Debug, "valeur = 42");           // Console seulement
}
```

---

#### Command

Encapsuler une action comme un objet — undo/redo, queues, transactions.

```rust
trait Command {
    fn execute(&self);
    fn undo(&self);
}

struct Light { on: std::cell::Cell<bool> }
impl Light {
    fn new() -> Self { Self { on: std::cell::Cell::new(false) } }
    fn turn_on(&self)  { self.on.set(true);  println!("Lumière ON");  }
    fn turn_off(&self) { self.on.set(false); println!("Lumière OFF"); }
}

struct TurnOnCommand<'a>  { light: &'a Light }
struct TurnOffCommand<'a> { light: &'a Light }

impl Command for TurnOnCommand<'_> {
    fn execute(&self) { self.light.turn_on();  }
    fn undo(&self)    { self.light.turn_off(); }
}
impl Command for TurnOffCommand<'_> {
    fn execute(&self) { self.light.turn_off(); }
    fn undo(&self)    { self.light.turn_on();  }
}

struct RemoteControl { history: Vec<Box<dyn Command>> }
impl RemoteControl {
    fn new() -> Self { Self { history: vec![] } }
    fn press(&mut self, cmd: Box<dyn Command>) {
        cmd.execute();
        self.history.push(cmd);
    }
    fn undo_last(&mut self) {
        if let Some(cmd) = self.history.pop() { cmd.undo(); }
    }
}

fn main() {
    let light = Light::new();
    let mut remote = RemoteControl::new();
    remote.press(Box::new(TurnOnCommand  { light: &light }));
    remote.press(Box::new(TurnOffCommand { light: &light }));
    remote.undo_last(); // Lumière ON
    remote.undo_last(); // Lumière OFF
}
```

---

#### Iterator (pattern GoF)

En Rust, c'est un trait natif. Implémentez `Iterator` et vous obtenez `map`, `filter`, `collect` gratuitement.

```rust
struct Range { current: u32, end: u32, step: u32 }

impl Range {
    fn new(start: u32, end: u32, step: u32) -> Self {
        Self { current: start, end, step }
    }
}

impl Iterator for Range {
    type Item = u32;
    fn next(&mut self) -> Option<u32> {
        if self.current >= self.end { return None; }
        let val = self.current;
        self.current += self.step;
        Some(val)
    }
}

fn main() {
    let sum: u32 = Range::new(0, 100, 2)
        .filter(|x| x % 6 == 0)
        .map(|x| x * x)
        .sum();
    println!("Somme : {}", sum);
}
```

---

#### Observer

Notification d'abonnés lors d'un changement d'état.

```rust
trait Observer {
    fn update(&self, event: &str, value: f64);
}

struct Logger    { name: String }
struct Alerter   { threshold: f64 }

impl Observer for Logger {
    fn update(&self, event: &str, value: f64) {
        println!("[LOG {}] {} = {:.2}", self.name, event, value);
    }
}
impl Observer for Alerter {
    fn update(&self, event: &str, value: f64) {
        if value > self.threshold {
            println!("[ALERTE] {} dépasse le seuil : {:.2} > {:.2}", event, value, self.threshold);
        }
    }
}

struct Sensor {
    observers: Vec<Box<dyn Observer>>,
    value:     f64,
}
impl Sensor {
    fn new() -> Self { Self { observers: vec![], value: 0.0 } }
    fn subscribe(&mut self, obs: impl Observer + 'static) {
        self.observers.push(Box::new(obs));
    }
    fn set_value(&mut self, event: &str, v: f64) {
        self.value = v;
        for obs in &self.observers { obs.update(event, v); }
    }
}

fn main() {
    let mut sensor = Sensor::new();
    sensor.subscribe(Logger  { name: "sensor1".into() });
    sensor.subscribe(Alerter { threshold: 80.0 });
    sensor.set_value("temperature", 72.5);
    sensor.set_value("temperature", 95.0);
}
```

---

#### Strategy

Sélectionner un algorithme à l'exécution. En Rust : trait objects ou closures.

```rust
// Version avec closures — plus légère
fn sort_numbers(mut data: Vec<i32>, strategy: impl Fn(&i32, &i32) -> std::cmp::Ordering) -> Vec<i32> {
    data.sort_by(strategy);
    data
}

fn main() {
    let nums = vec![5, 2, 8, 1, 9, 3];

    let asc  = sort_numbers(nums.clone(), |a, b| a.cmp(b));
    let desc = sort_numbers(nums.clone(), |a, b| b.cmp(a));
    let abs_sort = sort_numbers(nums.clone(), |a, b| a.abs().cmp(&b.abs()));

    println!("Asc       : {:?}", asc);
    println!("Desc      : {:?}", desc);
    println!("Abs sort  : {:?}", abs_sort);
}
```

```rust
// Version avec trait — si la stratégie a un état
trait Compressor {
    fn compress(&self, data: &[u8]) -> Vec<u8>;
    fn name(&self) -> &str;
}

struct GzipCompressor;
struct ZstdCompressor;

impl Compressor for GzipCompressor {
    fn compress(&self, data: &[u8]) -> Vec<u8> { data.to_vec() /* ... */ }
    fn name(&self) -> &str { "gzip" }
}
impl Compressor for ZstdCompressor {
    fn compress(&self, data: &[u8]) -> Vec<u8> { data.to_vec() /* ... */ }
    fn name(&self) -> &str { "zstd" }
}

struct Archiver { strategy: Box<dyn Compressor> }
impl Archiver {
    fn new(strategy: Box<dyn Compressor>) -> Self { Self { strategy } }
    fn archive(&self, data: &[u8]) {
        let compressed = self.strategy.compress(data);
        println!("Archivé avec {} : {} bytes", self.strategy.name(), compressed.len());
    }
}
```

---

#### State

L'état d'un objet change son comportement. En Rust, deux approches :
la version OOP classique via trait objects, ou la version idiomatique via `enum`.

```rust
// Version idiomatique Rust : enum (recommandée)
#[derive(Debug)]
enum TrafficLight { Red, Yellow, Green }

impl TrafficLight {
    fn next(self) -> Self {
        match self {
            Self::Red    => Self::Green,
            Self::Green  => Self::Yellow,
            Self::Yellow => Self::Red,
        }
    }
    fn duration_secs(&self) -> u32 {
        match self {
            Self::Red    => 60,
            Self::Green  => 45,
            Self::Yellow => 5,
        }
    }
    fn can_go(&self) -> bool {
        matches!(self, Self::Green)
    }
}

fn main() {
    let mut light = TrafficLight::Red;
    for _ in 0..6 {
        println!("{:?} — {}s — go={}", light, light.duration_secs(), light.can_go());
        light = light.next();
    }
}
```

---

#### Template Method

Squelette d'algorithme dans une classe de base, étapes déléguées aux sous-types.
En Rust : trait avec méthodes par défaut + hook methods.

```rust
trait DataMiner {
    // Template method — le squelette fixe
    fn mine(&self, path: &str) {
        let raw  = self.extract(path);
        let data = self.parse(&raw);
        let result = self.analyze(&data);
        self.report(&result);
    }

    // Étapes à implémenter
    fn extract(&self, path: &str) -> String;
    fn parse(&self, raw: &str)    -> Vec<f64>;

    // Étapes avec comportement par défaut (override possible)
    fn analyze(&self, data: &[f64]) -> f64 {
        data.iter().sum::<f64>() / data.len() as f64  // moyenne par défaut
    }
    fn report(&self, result: &f64) {
        println!("Résultat : {:.2}", result);
    }
}

struct CsvMiner;
impl DataMiner for CsvMiner {
    fn extract(&self, path: &str) -> String {
        format!("1.0,2.0,3.0,4.0,5.0 // from {}", path)
    }
    fn parse(&self, raw: &str) -> Vec<f64> {
        raw.split(',').filter_map(|s| s.trim().parse().ok()).collect()
    }
}

fn main() {
    CsvMiner.mine("data.csv");
}
```

---

#### Visitor

Séparer un algorithme de la structure sur laquelle il opère.
En Rust, le pattern matching sur `enum` remplace souvent le Visitor classique.

```rust
// Version enum (idiomatique Rust)
enum Expr {
    Num(f64),
    Add(Box<Expr>, Box<Expr>),
    Mul(Box<Expr>, Box<Expr>),
}

// "Visiteur" = fonction récursive sur l'enum
fn eval(expr: &Expr) -> f64 {
    match expr {
        Expr::Num(n)      => *n,
        Expr::Add(l, r)   => eval(l) + eval(r),
        Expr::Mul(l, r)   => eval(l) * eval(r),
    }
}

fn pretty_print(expr: &Expr) -> String {
    match expr {
        Expr::Num(n)      => n.to_string(),
        Expr::Add(l, r)   => format!("({} + {})", pretty_print(l), pretty_print(r)),
        Expr::Mul(l, r)   => format!("({} * {})", pretty_print(l), pretty_print(r)),
    }
}

fn main() {
    // (2 + 3) * 4
    let expr = Expr::Mul(
        Box::new(Expr::Add(Box::new(Expr::Num(2.0)), Box::new(Expr::Num(3.0)))),
        Box::new(Expr::Num(4.0)),
    );
    println!("{} = {}", pretty_print(&expr), eval(&expr)); // "(2 + 3) * 4 = 20"
}
```

---

#### Mediator

Centralise les communications entre composants pour éviter le couplage direct.

```rust
use std::collections::HashMap;

struct EventBus {
    subscribers: HashMap<String, Vec<Box<dyn Fn(&str)>>>,
}

impl EventBus {
    fn new() -> Self { Self { subscribers: HashMap::new() } }

    fn subscribe(&mut self, event: &str, handler: impl Fn(&str) + 'static) {
        self.subscribers.entry(event.to_string()).or_default().push(Box::new(handler));
    }

    fn publish(&self, event: &str, data: &str) {
        if let Some(handlers) = self.subscribers.get(event) {
            for h in handlers { h(data); }
        }
    }
}

fn main() {
    let mut bus = EventBus::new();

    bus.subscribe("user.created", |data| println!("Mail service : bienvenue {}", data));
    bus.subscribe("user.created", |data| println!("Audit log   : créé {}", data));
    bus.subscribe("order.placed", |data| println!("Stock service: réserver {}", data));

    bus.publish("user.created", "Alice");
    bus.publish("order.placed", "item-42");
}
```

---

#### Memento

Sauvegarder et restaurer l'état interne d'un objet (undo).

```rust
#[derive(Clone)]
struct EditorState { content: String, cursor: usize }

struct Editor {
    state:   EditorState,
    history: Vec<EditorState>,
}

impl Editor {
    fn new() -> Self {
        Self { state: EditorState { content: String::new(), cursor: 0 }, history: vec![] }
    }

    fn type_text(&mut self, text: &str) {
        self.history.push(self.state.clone());   // sauvegarde avant modification
        self.state.content.push_str(text);
        self.state.cursor = self.state.content.len();
    }

    fn undo(&mut self) {
        if let Some(prev) = self.history.pop() {
            self.state = prev;
        }
    }

    fn content(&self) -> &str { &self.state.content }
}

fn main() {
    let mut ed = Editor::new();
    ed.type_text("Hello");
    ed.type_text(", World");
    println!("{}", ed.content());  // "Hello, World"
    ed.undo();
    println!("{}", ed.content());  // "Hello"
    ed.undo();
    println!("{}", ed.content());  // ""
}
```

---

#### Interpreter

Définir une grammaire et un interpréteur. En Rust, les enums récursifs sont naturels.

```rust
// Mini-langage booléen : AND, OR, NOT, valeurs
enum BoolExpr {
    Literal(bool),
    Not(Box<BoolExpr>),
    And(Box<BoolExpr>, Box<BoolExpr>),
    Or (Box<BoolExpr>, Box<BoolExpr>),
}

impl BoolExpr {
    fn eval(&self) -> bool {
        match self {
            Self::Literal(b)    => *b,
            Self::Not(e)        => !e.eval(),
            Self::And(l, r)     => l.eval() && r.eval(),
            Self::Or(l, r)      => l.eval() || r.eval(),
        }
    }
}

fn main() {
    // NOT (true AND false) OR true
    let expr = BoolExpr::Or(
        Box::new(BoolExpr::Not(
            Box::new(BoolExpr::And(
                Box::new(BoolExpr::Literal(true)),
                Box::new(BoolExpr::Literal(false)),
            ))
        )),
        Box::new(BoolExpr::Literal(true)),
    );
    println!("{}", expr.eval()); // true
}
```

---

### Résumé — patterns vs idiomes Rust

| Pattern GoF | Idiome Rust préféré |
|-------------|---------------------|
| Singleton | `OnceLock<Mutex<T>>` — ou injection de dépendances |
| Factory Method | `fn() -> Box<dyn Trait>` ou `match` |
| Builder | Méthodes chaînées + `build() -> Result<T, E>` |
| Prototype | `#[derive(Clone)]` |
| Adapter | `impl Trait for Wrapper` |
| Decorator | Génériques `struct Deco<T: Trait>(T)` |
| Flyweight | `Arc<T>` partagé dans un cache |
| Strategy | Closure `impl Fn(...)` ou `Box<dyn Trait>` |
| State | `enum` + `match` exhaustif |
| Observer | `Vec<Box<dyn Fn(...)>>` ou channels |
| Iterator | `impl Iterator for MyType` |
| Visitor | `match` sur `enum` récursif |
| Command | Closure capturée ou `Box<dyn Fn()>` |
| Memento | `.clone()` de la state struct |

---

## 21. Références rapides

| Besoin | Crate recommandée |
|--------|-------------------|
| HTTP client | `reqwest` |
| HTTP server / API REST | `axum` ou `actix-web` |
| Async runtime | `tokio` |
| Sérialisation | `serde` + `serde_json` |
| Gestion d'erreurs (app) | `anyhow` |
| Gestion d'erreurs (lib) | `thiserror` |
| ORM | `sqlx` (async) ou `diesel` |
| CLI | `clap` |
| Logging | `tracing` |
| Benchmarks | `criterion` |
| Date/heure | `chrono` ou `time` |
| Regex | `regex` |
| UUID | `uuid` |
| Variables d'env | `dotenvy` |
| Config | `config` |

### Ressources pour aller plus loin

- **The Book** : [doc.rust-lang.org/book](https://doc.rust-lang.org/book) — la référence officielle, excellente
- **Rustlings** : exercices interactifs pour apprendre l'ownership
- **Rust by Example** : [doc.rust-lang.org/rust-by-example](https://doc.rust-lang.org/rust-by-example)
- **docs.rs** : documentation de toutes les crates

---

*Document généré pour Rust Edition 2021 (rustc 1.78+).*

