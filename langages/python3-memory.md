# Python 3

17 sections couvrant tout ce qu'un senior doit savoir. Les points les plus importants à retenir si vous venez de Go/PHP/JS :

**Ce qui va vous surprendre le plus :**
- L'indentation est syntaxique — pas juste du style.
- Le GIL : Python est mono-thread CPU par défaut. Pour du vrai parallélisme, `multiprocessing`. Pour de l'I/O concurrente, `asyncio`.
- Les arguments mutables par défaut (`def f(lst=[])`) — piège classique qui brûle tout le monde une fois.
- `is` vs `==` — l'un compare l'identité, l'autre la valeur.

**Ce qui va vous plaire :**
- Les comprehensions (`[x**2 for x in range(10) if x%2==0]`) — expressives et idiomatiques.
- Les f-strings — `f"{value:.2f}"` est plus propre que tout équivalent Go/PHP/JS.
- Les dataclasses — l'équivalent d'un `struct` Go avec `__init__`/`__repr__`/`__eq__` gratuits.
- `match` (3.10+) — un pattern matching qui dépasse largement le `switch` de Go.

# Python 3 — Aide memoire

> Niveau : vous savez programmer. Ce document saute le "hello world" et va droit
> aux points qui surprennent ou qui sont différents de ce que vous connaissez.

---

## 1. Philosophie & particularités

Python est **dynamiquement typé**, **interprété**, et **orienté "lisibilité"**.
Son mantra tient en une ligne :

```python
import this  # The Zen of Python — lisez-le une fois
```

Points clés à intégrer dès le début :

- **L'indentation EST la syntaxe.** Pas d'accolades. 4 espaces, point.
- **Tout est objet.** Les fonctions, les classes, les modules, les types primitifs.
- **Duck typing.** Si ça marche comme un canard, c'est un canard. Pas d'interface explicite requise (mais vous pouvez en définir via `ABC`).
- **Batteries included.** La stdlib est massive ; cherchez-y avant d'installer un package.

---

## 2. Variables & types de base

```python
x = 42          # int (précision arbitraire, pas d'overflow)
y = 3.14        # float (IEEE 754 double)
s = "hello"     # str (Unicode par défaut, immuable)
b = b"bytes"    # bytes
ok = True       # bool (True/False avec majuscule)
n = None        # None ≈ null/nil

# Plusieurs assignations
a, b, c = 1, 2, 3
first, *rest = [1, 2, 3, 4]   # rest = [2, 3, 4]

# Pas de constantes natives — convention : NOM_MAJUSCULE
MAX_RETRY = 3
```

**vs Go** : pas de déclaration de type, pas de `:=` vs `=`. Une seule syntaxe.
**vs JS** : pas de `var/let/const`. Pas de `undefined`. `None` est la seule valeur "absente".
**vs PHP** : pas de `$`. Pas de point-virgule.

---

## 3. Structures de données natives

### list — tableau dynamique

```python
lst = [1, 2, 3]
lst.append(4)
lst.extend([5, 6])
lst[0]      # 1
lst[-1]     # 6  (index négatif = depuis la fin)
lst[1:3]    # [2, 3]  (slice)
lst[::-1]   # [6, 5, 4, 3, 2, 1]  (reverse)

# list comprehension — idiom fondamental
squares = [x**2 for x in range(10) if x % 2 == 0]
```

### dict — hashmap ordonnée (depuis 3.7)

```python
d = {"key": "value", "n": 42}
d["key"]            # "value"
d.get("missing", 0) # 0 — pas de KeyError
d.setdefault("k", []).append(1)

# dict comprehension
inv = {v: k for k, v in d.items()}

# Merge (3.9+)
merged = d1 | d2
```

### tuple — liste immuable

```python
point = (1, 2)
x, y = point           # unpacking
single = (42,)         # virgule obligatoire pour un tuple d'un élément

# Named tuple — léger, immuable
from collections import namedtuple
Point = namedtuple("Point", ["x", "y"])
p = Point(1, 2)
p.x  # 1
```

### set — ensemble sans doublons

```python
s = {1, 2, 3}
s.add(4)
s & {2, 4}   # intersection
s | {5}      # union
s - {1}      # différence
```

### Comparaison avec Go/JS

| Structure | Python | Go | JS |
|-----------|--------|----|----|
| Tableau dynamique | `list` | `[]T` / `append` | `Array` |
| Hashmap | `dict` | `map[K]V` | `Object` / `Map` |
| Ensemble | `set` | `map[T]struct{}` | `Set` |
| Immuable | `tuple` | _(struct value)_ | `Object.freeze` |

---

## 4. Strings

```python
name = "Alice"
f"Bonjour {name}"          # f-string (3.6+) — préférer cette syntaxe
f"2+2 = {2+2}"             # expressions dans les {}
f"{value:.2f}"             # formatage printf-like dans f-string

# Multiligne
sql = """
    SELECT *
    FROM users
    WHERE id = %s
"""

# Méthodes utiles
"hello world".split()          # ['hello', 'world']
", ".join(["a", "b", "c"])     # 'a, b, c'
"  strip me  ".strip()         # 'strip me'
"hello".startswith("he")       # True
"UPPER".lower()                # 'upper'
```

**vs Go** : les strings Python sont Unicode nativement. Pas de `[]byte` à gérer.
**vs JS** : les template literals (`\`${}\``) sont l'équivalent des f-strings.

---

## 5. Contrôle de flux

```python
# if / elif / else
if x > 0:
    print("positif")
elif x == 0:
    print("zéro")
else:
    print("négatif")

# Ternaire
result = "pair" if x % 2 == 0 else "impair"

# for — itère sur n'importe quel itérable
for item in my_list:
    ...

for i, item in enumerate(my_list):   # avec index
    ...

for k, v in my_dict.items():         # clé + valeur
    ...

# while
while condition:
    ...

# match (3.10+) — pattern matching, proche du switch Go mais bien plus puissant
match command:
    case "quit":
        quit()
    case "go" | "move":
        move()
    case {"action": action, "object": obj}:   # match sur dict
        do(action, obj)
    case _:
        unknown()
```

**Pas de `do/while`** — utilisez `while True: ... if cond: break`.

---

## 6. Fonctions

```python
def greet(name: str, greeting: str = "Bonjour") -> str:
    return f"{greeting}, {name}"

# Arguments positionnels et nommés
greet("Alice")
greet("Alice", greeting="Salut")
greet(greeting="Salut", name="Alice")

# *args et **kwargs
def variadic(*args, **kwargs):
    print(args)    # tuple
    print(kwargs)  # dict

variadic(1, 2, 3, key="val")

# Unpacking à l'appel
args = [1, 2]
kw   = {"greeting": "Hey"}
greet(*args, **kw)

# Keyword-only args (après *)
def strict(*, name: str, age: int) -> str:
    return f"{name} ({age})"

strict(name="Alice", age=30)  # OK
strict("Alice", 30)           # TypeError
```

### Fonctions de première classe

```python
def apply(func, value):
    return func(value)

apply(str.upper, "hello")   # 'HELLO'
apply(lambda x: x * 2, 5)  # 10

# Fermeture (closure)
def make_multiplier(n):
    def multiply(x):
        return x * n
    return multiply

double = make_multiplier(2)
double(5)  # 10
```

### Décorateurs

Un décorateur = une fonction qui enveloppe une autre fonction. Équivalent d'un middleware ou d'un Higher-Order Function.

```python
import functools
import time

def timer(func):
    @functools.wraps(func)  # préserve __name__, __doc__
    def wrapper(*args, **kwargs):
        start = time.perf_counter()
        result = func(*args, **kwargs)
        print(f"{func.__name__} : {time.perf_counter() - start:.3f}s")
        return result
    return wrapper

@timer
def slow():
    time.sleep(0.5)

slow()  # affiche le temps d'exécution
```

Décorateur avec paramètres :

```python
def retry(max_attempts=3):
    def decorator(func):
        @functools.wraps(func)
        def wrapper(*args, **kwargs):
            for attempt in range(max_attempts):
                try:
                    return func(*args, **kwargs)
                except Exception as e:
                    if attempt == max_attempts - 1:
                        raise
        return wrapper
    return decorator

@retry(max_attempts=5)
def flaky_api_call():
    ...
```

**vs Go** : pas de middleware natif, mais le pattern est similaire à `http.Handler` wrapping.
**vs JS** : identique aux HOF / decorators ES2023.
**vs PHP** : similaire aux middlewares Laravel, mais natif dans le langage.

---

## 7. Gestion des erreurs

Python utilise les **exceptions**, pas les valeurs d'erreur (contrairement à Go).

```python
# Lever une exception
raise ValueError("valeur invalide")
raise RuntimeError("quelque chose a mal tourné") from original_error

# Attraper
try:
    result = int("abc")
except ValueError as e:
    print(f"Erreur de valeur : {e}")
except (TypeError, KeyError):
    print("Type ou clé invalide")
except Exception as e:
    print(f"Inattendu : {e}")
    raise   # re-raise
else:
    # Exécuté si PAS d'exception
    print(f"Résultat : {result}")
finally:
    # Toujours exécuté
    cleanup()

# Exception personnalisée
class AppError(Exception):
    def __init__(self, message: str, code: int = 500):
        super().__init__(message)
        self.code = code

raise AppError("not found", code=404)
```

### Context managers (`with`)

Équivalent de `defer` en Go ou d'un `try/finally` propre.

```python
# Fichiers
with open("file.txt", "r") as f:
    content = f.read()
# f est automatiquement fermé ici

# Plusieurs ressources
with open("in.txt") as src, open("out.txt", "w") as dst:
    dst.write(src.read())

# Créer le vôtre
from contextlib import contextmanager

@contextmanager
def timer_ctx(label: str):
    start = time.perf_counter()
    try:
        yield
    finally:
        print(f"{label} : {time.perf_counter() - start:.3f}s")

with timer_ctx("ma section"):
    heavy_computation()
```

---

## 8. Orienté Objet

### Classe de base

```python
class Animal:
    # Variable de classe (partagée entre instances)
    kingdom = "Animalia"

    def __init__(self, name: str, age: int):
        # Variables d'instance
        self.name = name
        self.age  = age
        self._internal = "convention privé"    # _ = "privé" (convention)
        self.__mangled  = "name-mangled"       # __ = name mangling réel

    def speak(self) -> str:
        raise NotImplementedError

    def __repr__(self) -> str:
        return f"Animal(name={self.name!r}, age={self.age})"

    def __str__(self) -> str:
        return self.name

    def __eq__(self, other) -> bool:
        if not isinstance(other, Animal):
            return NotImplemented
        return self.name == other.name


class Dog(Animal):
    def __init__(self, name: str, age: int, breed: str):
        super().__init__(name, age)
        self.breed = breed

    def speak(self) -> str:
        return "Woof!"
```

### Dunder methods (magic methods)

Les `__dunder__` permettent d'intégrer vos classes dans le protocole Python.

```python
class Vector:
    def __init__(self, x, y):
        self.x, self.y = x, y

    def __add__(self, other):   return Vector(self.x + other.x, self.y + other.y)
    def __mul__(self, scalar):  return Vector(self.x * scalar,  self.y * scalar)
    def __len__(self):          return 2
    def __iter__(self):         yield self.x; yield self.y
    def __getitem__(self, i):   return (self.x, self.y)[i]
    def __repr__(self):         return f"Vector({self.x}, {self.y})"
    def __abs__(self):          return (self.x**2 + self.y**2) ** 0.5

v = Vector(3, 4)
abs(v)      # 5.0
v + v       # Vector(6, 8)
x, y = v    # unpacking grâce à __iter__
```

### dataclass — struct moderne

```python
from dataclasses import dataclass, field

@dataclass
class Config:
    host: str
    port: int = 8080
    tags: list[str] = field(default_factory=list)

    # __init__, __repr__, __eq__ générés automatiquement

@dataclass(frozen=True)   # immuable, hashable
class Point:
    x: float
    y: float
```

**vs Go** : `dataclass` ≈ `struct` avec méthodes auto-générées.

### Abstract Base Classes

```python
from abc import ABC, abstractmethod

class Storage(ABC):
    @abstractmethod
    def read(self, key: str) -> bytes: ...

    @abstractmethod
    def write(self, key: str, data: bytes) -> None: ...

class RedisStorage(Storage):
    def read(self, key): ...
    def write(self, key, data): ...
```

### Properties

```python
class Circle:
    def __init__(self, radius: float):
        self._radius = radius

    @property
    def radius(self) -> float:
        return self._radius

    @radius.setter
    def radius(self, value: float):
        if value < 0:
            raise ValueError("radius must be non-negative")
        self._radius = value

    @property
    def area(self) -> float:
        return 3.14159 * self._radius ** 2

c = Circle(5)
c.radius = 10    # passe par le setter
c.area           # calculé à la volée
```

---

## 9. Type hints & mypy

Python reste dynamique, mais les annotations sont la norme depuis 3.5+.

```python
from typing import Optional, Union, Any
from collections.abc import Callable, Iterator, Generator

def process(items: list[int], callback: Callable[[int], str]) -> dict[str, int]:
    return {callback(i): i for i in items}

# Optional = T | None
def find(name: str) -> Optional[str]:
    ...

# Union (3.10+ : X | Y)
def parse(val: int | str) -> int:
    ...

# TypeVar pour le générique
from typing import TypeVar
T = TypeVar("T")

def first(lst: list[T]) -> T:
    return lst[0]

# TypedDict
from typing import TypedDict

class UserDict(TypedDict):
    name: str
    age:  int

# Protocol — duck typing statique (équivalent interface Go)
from typing import Protocol

class Drawable(Protocol):
    def draw(self) -> None: ...
```

Lancer mypy :

```bash
mypy --strict my_module.py
```

---

## 10. Generators & Iterators

Fondamental en Python — comprendre `yield` change tout.

```python
# Generator function
def fibonacci():
    a, b = 0, 1
    while True:
        yield a
        a, b = b, a + b

gen = fibonacci()
next(gen)  # 0
next(gen)  # 1
next(gen)  # 1

# Consommation contrôlée
from itertools import islice
list(islice(fibonacci(), 10))  # [0, 1, 1, 2, 3, 5, 8, 13, 21, 34]

# Generator expression (comme une list comp mais lazy)
squares = (x**2 for x in range(1_000_000))   # rien n'est calculé ici
sum(squares)   # calculé au fur et à mesure — O(1) mémoire

# yield from — délégation
def chain(*iterables):
    for it in iterables:
        yield from it
```

**vs Go** : équivalent des goroutines + channels pour le pipeline de données, mais en séquentiel.

---

## 11. Concurrence & parallélisme

Le **GIL (Global Interpreter Lock)** est la grande particularité Python :
un seul thread Python s'exécute à la fois dans CPython.

### asyncio — I/O concurrente (le vrai use case)

```python
import asyncio
import aiohttp

async def fetch(session: aiohttp.ClientSession, url: str) -> str:
    async with session.get(url) as resp:
        return await resp.text()

async def main():
    urls = ["https://example.com", "https://httpbin.org/get"]

    async with aiohttp.ClientSession() as session:
        # Lancer toutes les requêtes en parallèle
        tasks = [fetch(session, url) for url in urls]
        results = await asyncio.gather(*tasks)

    for url, result in zip(urls, results):
        print(f"{url}: {len(result)} bytes")

asyncio.run(main())
```

```python
# Timeout, annulation
async def with_timeout():
    try:
        async with asyncio.timeout(5.0):   # 3.11+
            await long_operation()
    except TimeoutError:
        print("Trop lent")

# Queue async
queue = asyncio.Queue()

async def producer():
    for i in range(10):
        await queue.put(i)

async def consumer():
    while True:
        item = await queue.get()
        process(item)
        queue.task_done()
```

**vs Go** : `async/await` ≈ goroutines légères, mais mono-thread. `asyncio.gather` ≈ `sync.WaitGroup` + goroutines.

### threading — utile pour les I/O bloquantes (libs C, JDBC…)

```python
import threading

def worker(n):
    print(f"Thread {n}")

threads = [threading.Thread(target=worker, args=(i,)) for i in range(5)]
for t in threads: t.start()
for t in threads: t.join()

# Thread-safe avec Lock
lock = threading.Lock()
counter = 0

def increment():
    global counter
    with lock:
        counter += 1
```

### multiprocessing — vrai parallélisme CPU

```python
from multiprocessing import Pool

def cpu_heavy(x):
    return x ** 2

with Pool(processes=4) as pool:
    results = pool.map(cpu_heavy, range(100))

# Recommandé : ProcessPoolExecutor
from concurrent.futures import ProcessPoolExecutor

with ProcessPoolExecutor(max_workers=4) as ex:
    futures = [ex.submit(cpu_heavy, i) for i in range(100)]
    results = [f.result() for f in futures]
```

### Résumé concurrence

| Besoin | Solution |
|--------|----------|
| I/O réseau / fichiers async | `asyncio` + `aiohttp`/`aiofiles` |
| I/O bloquante (lib C) | `threading` |
| CPU-bound (calcul pur) | `multiprocessing` / `ProcessPoolExecutor` |
| Mix des deux | `asyncio` + `loop.run_in_executor` |

---

## 12. Modules & packages

```python
# Importer
import os
import os.path
from pathlib import Path          # préféré à os.path
from typing import Optional

# Import avec alias
import numpy as np
import pandas as pd

# Import relatif (dans un package)
from . import sibling_module
from ..utils import helper

# __all__ — contrôle l'API publique du module
__all__ = ["MyClass", "my_function"]
```

Structure d'un package :

```
my_package/
├── __init__.py        # rend le dossier importable
├── core.py
├── utils/
│   ├── __init__.py
│   └── helpers.py
└── tests/
    └── test_core.py
```

---

## 13. Stdlib — highlights

```python
# Chemins — Path est bien supérieur à os.path
from pathlib import Path

p = Path("/tmp/data")
p.mkdir(parents=True, exist_ok=True)
(p / "file.txt").write_text("hello")
(p / "file.txt").read_text()
list(p.glob("**/*.py"))

# JSON
import json
data = json.loads('{"key": 1}')
json.dumps(data, indent=2)

# datetime
from datetime import datetime, timedelta, timezone
now = datetime.now(tz=timezone.utc)
tomorrow = now + timedelta(days=1)
now.isoformat()

# dataclasses + json — pattern courant
from dataclasses import dataclass, asdict
json.dumps(asdict(my_dataclass))

# collections
from collections import defaultdict, Counter, deque
word_count = Counter("mississippi".split())
word_count.most_common(3)

graph = defaultdict(list)
graph["a"].append("b")

# itertools
from itertools import chain, product, combinations, groupby

# functools
from functools import lru_cache, partial, reduce

@lru_cache(maxsize=128)
def fib(n):
    return n if n < 2 else fib(n-1) + fib(n-2)

# subprocess
import subprocess
result = subprocess.run(["terraform", "version"], capture_output=True, text=True)
result.stdout

# logging
import logging
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")
logger = logging.getLogger(__name__)
logger.info("démarrage")
logger.error("erreur", exc_info=True)
```

---

## 14. Tooling

### Gestion des environnements et dépendances

```bash
# Environnement virtuel (built-in, toujours l'utiliser)
python3 -m venv .venv
source .venv/bin/activate

# pip
pip install requests
pip freeze > requirements.txt
pip install -r requirements.txt

# Poetry — recommandé pour les projets sérieux
poetry new my-project
poetry add requests
poetry add --dev pytest mypy ruff
poetry run python main.py
```

**vs Go** : `poetry` ≈ `go mod`. `pyproject.toml` ≈ `go.mod`.

### Linting & formatting

```bash
# ruff — linter + formatter ultra-rapide (remplace flake8 + isort + black)
pip install ruff
ruff check .
ruff format .

# mypy — vérification de types
mypy --strict src/

# pyproject.toml
[tool.ruff]
line-length = 100
target-version = "py311"

[tool.mypy]
strict = true
```

### Tests avec pytest

```python
# test_math.py
import pytest
from my_module import divide

def test_divide_normal():
    assert divide(10, 2) == 5.0

def test_divide_by_zero():
    with pytest.raises(ZeroDivisionError):
        divide(1, 0)

@pytest.mark.parametrize("a,b,expected", [
    (4, 2, 2.0),
    (9, 3, 3.0),
    (0, 5, 0.0),
])
def test_divide_parametrized(a, b, expected):
    assert divide(a, b) == expected

# Fixtures
@pytest.fixture
def db_connection():
    conn = create_connection()
    yield conn           # le yield sépare setup / teardown
    conn.close()

def test_query(db_connection):
    result = db_connection.execute("SELECT 1")
    assert result == 1
```

```bash
pytest -v                   # verbose
pytest -k "test_divide"     # filtre par nom
pytest --tb=short           # traceback court
pytest --cov=src            # coverage
```

---

## 15. Pièges courants pour les vélétérans d'autres langages

### Mutabilité des arguments par défaut

```python
# MAUVAIS — la liste est créée une seule fois !
def append_to(item, lst=[]):
    lst.append(item)
    return lst

append_to(1)  # [1]
append_to(2)  # [1, 2]  ← SURPRISE

# BON
def append_to(item, lst=None):
    if lst is None:
        lst = []
    lst.append(item)
    return lst
```

### `is` vs `==`

```python
a = [1, 2, 3]
b = [1, 2, 3]

a == b   # True  — comparaison de valeur
a is b   # False — comparaison d'identité (même objet en mémoire)

# is None est correct (None est un singleton)
if x is None: ...
if x is not None: ...
```

### Portée des variables (LEGB)

```python
x = "global"

def outer():
    x = "outer"
    def inner():
        nonlocal x     # modifie outer, pas global
        x = "inner"
    inner()
    print(x)  # "inner"

# global — à éviter, signe de mauvaise architecture
def bad():
    global x
    x = "modified"
```

### Copie vs référence

```python
a = [1, 2, 3]
b = a          # même objet !
b.append(4)
print(a)       # [1, 2, 3, 4]

# Copie superficielle
b = a.copy()         # ou a[:]
b = list(a)

# Copie profonde
import copy
b = copy.deepcopy(a)
```

### `__init__` vs `__new__`

`__init__` initialise une instance déjà créée. `__new__` la crée (rarement utile, sauf pour les singletons ou les métaclasses).

### Strings et encodage

```python
# str = Unicode, bytes = octets bruts
s = "héllo"
b = s.encode("utf-8")    # str → bytes
s2 = b.decode("utf-8")   # bytes → str

# Toujours spécifier l'encoding lors des I/O fichier
with open("f.txt", "r", encoding="utf-8") as f:
    ...
```

### Comparaison de nombres flottants

```python
0.1 + 0.2 == 0.3          # False (IEEE 754)
abs(0.1 + 0.2 - 0.3) < 1e-9  # True

import math
math.isclose(0.1 + 0.2, 0.3)  # True
```

---

## 16. Patterns idiomatiques

```python
# EAFP vs LBYL
# Go/PHP : vérifier avant (LBYL)
if key in d:
    val = d[key]

# Python idiomatique : essayer et attraper (EAFP)
try:
    val = d[key]
except KeyError:
    val = default

# Encore mieux
val = d.get(key, default)

# Walrus operator := (3.8+) — assigner et tester en une ligne
while chunk := f.read(8192):
    process(chunk)

if m := re.search(pattern, text):
    print(m.group(0))

# Enumerate plutôt qu'un index manuel
for i, item in enumerate(items, start=1):
    print(f"{i}. {item}")

# zip
for name, score in zip(names, scores):
    print(f"{name}: {score}")

# any / all
any(x > 0 for x in values)
all(x > 0 for x in values)

# Sorted avec clé
sorted(users, key=lambda u: u.age, reverse=True)
sorted(users, key=lambda u: (u.role, u.name))

# Unpacking avancé
head, *tail = [1, 2, 3, 4, 5]
*init, last = [1, 2, 3, 4, 5]
first, *middle, last = [1, 2, 3, 4, 5]
```

---

## 17. Références rapides

| Besoin | Solution recommandée |
|--------|----------------------|
| HTTP client sync | `httpx` ou `requests` |
| HTTP client async | `aiohttp` ou `httpx` (async) |
| API REST server | `FastAPI` |
| ORM | `SQLAlchemy` (2.x) |
| Validation de données | `pydantic` (v2) |
| CLI | `typer` ou `click` |
| Gestion config | `pydantic-settings` |
| Data science | `pandas`, `numpy`, `polars` |
| Tests | `pytest` |
| Linting / format | `ruff` |
| Type checking | `mypy` |
| Package manager | `poetry` ou `uv` |

---

## Memory manager && mutuable and immutable object

*Document généré pour Python 3.11+. La plupart des exemples fonctionnent dès 3.9.*

La section 17 a été ajoutée. Voici ce qu'elle couvre :

**Heap vs Stack** — en Python tout est sur le heap, la stack ne contient que les frames d'appel avec des références. Très différent de Go où le compilateur décide via l'escape analysis.

**Garbage collector** — deux mécanismes combinés : reference counting (libération immédiate quand refcount = 0) + cycle collector pour les références circulaires. Le module `gc` expose tout ça.

**`__slots__`** — remplace le `__dict__` par un tableau fixe. Utile quand vous instanciez des millions d'objets (économie de 200+ bytes par instance).

**Mutables vs immuables** — tableau complet avec hashabilité. Les trois points clés : les immuables sont hashables (utilisables comme clé de dict/set), les mutables sont modifiés en place et partagés par référence, et `tuple` n'est immuable qu'en surface si ses éléments sont mutables.

**Pièges** — variable de classe mutable partagée entre instances, tuple contenant une liste (non hashable), `copy` vs `deepcopy` sur les imbriqués.

**`weakref`** — référence sans incrémenter le refcount, utile pour les caches qui ne doivent pas bloquer le GC.

**Profiling mémoire** — `sys.getsizeof`, `tracemalloc` (stdlib), `memory_profiler` (pip).


---

## 17. Mémoire : heap, stack, mutabilité

### Heap vs Stack en Python

En Go vous gérez explicitement la pile et le tas via le compilateur (escape analysis).
En Python, **tout est sur le heap** — même les entiers et les booleans.
La pile ne contient que les frames d'appel (références, pas les objets eux-mêmes).

```
Appel de fonction :
┌─────────────────────────────────────────────────────┐
│  STACK (frames d'appel CPython)                     │
│  ┌──────────────────┐                               │
│  │ frame: main()    │  → référence vers obj (heap)  │
│  ├──────────────────┤                               │
│  │ frame: foo()     │  → référence vers obj (heap)  │
│  └──────────────────┘                               │
└─────────────────────────────────────────────────────┘
         ↓ pointeurs
┌─────────────────────────────────────────────────────┐
│  HEAP (tous les objets Python)                      │
│  ┌──────────┐  ┌──────────┐  ┌────────────────┐    │
│  │ int(42)  │  │ str "hi" │  │ list [1, 2, 3] │    │
│  │ refcount │  │ refcount │  │ refcount       │    │
│  └──────────┘  └──────────┘  └────────────────┘    │
└─────────────────────────────────────────────────────┘
```

**Conséquence clé** : passer un objet à une fonction ne le copie jamais.
On passe toujours une **référence** (comme un pointeur Go, mais implicite).

```python
def modify(lst):
    lst.append(99)     # modifie l'objet original

data = [1, 2, 3]
modify(data)
print(data)   # [1, 2, 3, 99]  ← l'original est modifié
```

---

### Garbage Collector : reference counting + cycle collector

Python libère la mémoire via deux mécanismes :

**1. Reference counting** — compteur sur chaque objet, libération immédiate quand refcount = 0.

```python
import sys

x = [1, 2, 3]
sys.getrefcount(x)   # 2 (x + l'argument de getrefcount)

y = x                # refcount → 3
del y                # refcount → 2
del x                # refcount → 0 → libéré immédiatement
```

**2. Cycle collector** (`gc` module) — gère les références circulaires que le refcount ne peut pas détecter.

```python
import gc

# Référence circulaire : ni a ni b n'atteint refcount=0
a = {}
b = {"ref": a}
a["ref"] = b
del a, b
# Toujours en mémoire — le cycle collector le nettoiera au prochain passage

gc.collect()         # forcer un cycle de collecte
gc.get_count()       # (objets gen0, gen1, gen2)
gc.disable()         # désactiver (utile pour les benchmarks)
```

**vs Go** : Go a un GC concurrent tri-color mark-and-sweep. Python combine refcount (quasi-instantané) + cycle collector (tri-générationnel). Résultat : Python libère plus vite les objets non-cycliques, mais peut avoir des pauses sur les cycles.

---

### `__slots__` — contrôle de la mémoire heap par objet

Par défaut chaque instance stocke ses attributs dans un `__dict__` (un dict sur le heap).
`__slots__` remplace ce dict par un tableau fixe : moins de mémoire, accès plus rapide.

```python
import sys

class Normal:
    def __init__(self, x, y):
        self.x = x
        self.y = y

class Slotted:
    __slots__ = ("x", "y")
    def __init__(self, x, y):
        self.x = x
        self.y = y

n = Normal(1, 2)
s = Slotted(1, 2)

sys.getsizeof(n)           # ~48 bytes + dict ~232 bytes
sys.getsizeof(s)           # ~56 bytes, pas de dict

# Avec slots : pas d'ajout d'attributs dynamiques
s.z = 3   # AttributeError — intentionnel
```

Quand utiliser `__slots__` : classes instanciées en très grand nombre (millions de points, nœuds de graphe, lignes de données).

---

### Objets immuables vs mutables

C'est **la** distinction fondamentale en Python. Elle détermine la sécurité des partages, la hashabilité, et les surprises avec les fonctions.

| Type | Mutable | Hashable | Exemples |
|------|---------|----------|---------|
| `int`, `float`, `complex` | Non | Oui | `42`, `3.14` |
| `str` | Non | Oui | `"hello"` |
| `bytes` | Non | Oui | `b"data"` |
| `tuple` | Non* | Oui* | `(1, 2)` |
| `frozenset` | Non | Oui | `frozenset({1, 2})` |
| `bool` | Non | Oui | `True`, `False` |
| `NoneType` | Non | Oui | `None` |
| `list` | **Oui** | Non | `[1, 2, 3]` |
| `dict` | **Oui** | Non | `{"k": "v"}` |
| `set` | **Oui** | Non | `{1, 2, 3}` |
| `bytearray` | **Oui** | Non | `bytearray(b"data")` |
| instances de classe | **Oui** | Oui** | `MyClass()` |

\* Seulement si tous ses éléments sont immuables.
\*\* Hashable par identité d'objet par défaut (sauf si `__hash__` est supprimé).

```python
# Immuable — "modifier" crée un NOUVEL objet
s = "hello"
id(s)           # ex: 140234567
s += " world"
id(s)           # différent — s pointe vers un nouvel objet

# Mutable — modifié en place
lst = [1, 2]
id(lst)         # ex: 140234890
lst.append(3)
id(lst)         # identique — même objet modifié

# Vérifier l'identité
a = "hello"
b = "hello"
a is b          # True (interning des petites strings)

a = [1, 2]
b = [1, 2]
a is b          # False — deux objets distincts
a == b          # True  — même valeur
```

### Interning — optimisation des immuables

Python réutilise les petits entiers (-5 à 256) et certaines strings via un cache interne.

```python
a = 256
b = 256
a is b    # True  — même objet (interné)

a = 257
b = 257
a is b    # False — objets distincts (hors cache)

# Ne jamais se fier à `is` pour comparer des valeurs, seulement == ou `is None`
```

### Hashabilité et utilisation comme clé de dict/set

Un objet est hashable si son hash ne change jamais pendant sa vie.
Les mutables ne sont donc pas hashables (leur contenu peut changer).

```python
d = {}
d[(1, 2)] = "ok"      # tuple → hashable, OK comme clé
d[[1, 2]] = "err"     # TypeError: unhashable type: 'list'

s = {frozenset({1, 2}), frozenset({3, 4})}   # frozenset dans un set → OK
```

### Rendre une classe immuable

```python
from dataclasses import dataclass

@dataclass(frozen=True)     # génère __hash__, bloque __setattr__
class Point:
    x: float
    y: float

p = Point(1.0, 2.0)
p.x = 3.0   # FrozenInstanceError

# Utilisable comme clé de dict ou élément de set
cache = {Point(0, 0): "origin"}
```

Ou via `__setattr__` / `__delattr__` si vous n'utilisez pas dataclass :

```python
class Immutable:
    __slots__ = ("_x",)

    def __init__(self, x):
        object.__setattr__(self, "_x", x)   # contourne notre propre garde

    @property
    def x(self):
        return self._x

    def __setattr__(self, name, value):
        raise AttributeError("objet immuable")

    def __hash__(self):
        return hash(self._x)
```

### Mutable partagé — pièges courants

```python
# Piège 1 : liste partagée entre instances (variable de classe mutable)
class Bad:
    items = []          # partagée entre TOUTES les instances !

a, b = Bad(), Bad()
a.items.append(1)
print(b.items)          # [1]  ← surprise

class Good:
    def __init__(self):
        self.items = []  # une liste par instance

# Piège 2 : tuple "immuable" contenant un mutable
t = ([1, 2], [3, 4])
t[0].append(99)
print(t)        # ([1, 2, 99], [3, 4]) — le tuple n'a pas changé, mais son contenu si
hash(t)         # TypeError — non hashable car contient des listes

# Piège 3 : copy vs deepcopy sur imbriqué
import copy
original = [[1, 2], [3, 4]]
shallow  = copy.copy(original)       # nouvelle liste, mêmes sous-listes
deep     = copy.deepcopy(original)   # tout est copié récursivement

shallow[0].append(99)
print(original[0])   # [1, 2, 99]  ← partagé avec shallow
print(deep[0])       # [1, 2]      ← indépendant
```

### weakref — référence sans incrémenter le refcount

Utile pour les caches qui ne doivent pas empêcher le GC de libérer l'objet.

```python
import weakref

class Resource:
    def __init__(self, name):
        self.name = name
    def __del__(self):
        print(f"{self.name} libéré")

r = Resource("conn")
ref = weakref.ref(r)   # référence faible

ref()          # <Resource> — l'objet existe toujours
del r          # refcount → 0, libéré immédiatement
ref()          # None — l'objet n'existe plus

# WeakValueDictionary — cache qui n'empêche pas le GC
cache = weakref.WeakValueDictionary()
cache["key"] = Resource("cached")
# Libéré dès qu'aucune référence forte n'existe plus
```

### Profiling mémoire

```python
# Taille d'un objet (shallow — ne compte pas les objets référencés)
import sys
sys.getsizeof([])          # 56 bytes
sys.getsizeof([1, 2, 3])   # 88 bytes

# Taille totale récursive
import sys
def total_size(obj, seen=None):
    seen = seen or set()
    if id(obj) in seen:
        return 0
    seen.add(id(obj))
    size = sys.getsizeof(obj)
    if hasattr(obj, "__dict__"):
        size += total_size(obj.__dict__, seen)
    if hasattr(obj, "__iter__") and not isinstance(obj, (str, bytes)):
        size += sum(total_size(i, seen) for i in obj)
    return size

# tracemalloc — tracer les allocations (stdlib)
import tracemalloc
tracemalloc.start()

# ... votre code ...

snapshot = tracemalloc.take_snapshot()
for stat in snapshot.statistics("lineno")[:5]:
    print(stat)

# memory_profiler (pip install memory-profiler) — profil ligne par ligne
from memory_profiler import profile

@profile
def heavy():
    lst = [i for i in range(1_000_000)]
    return sum(lst)
```

---

## 18. Références rapides

| Besoin | Solution recommandée |
|--------|----------------------|
| HTTP client sync | `httpx` ou `requests` |
| HTTP client async | `aiohttp` ou `httpx` (async) |
| API REST server | `FastAPI` |
| ORM | `SQLAlchemy` (2.x) |
| Validation de données | `pydantic` (v2) |
| CLI | `typer` ou `click` |
| Gestion config | `pydantic-settings` |
| Data science | `pandas`, `numpy`, `polars` |
| Tests | `pytest` |
| Linting / format | `ruff` |
| Type checking | `mypy` |
| Package manager | `poetry` ou `uv` |

---

*Document généré pour Python 3.11+. La plupart des exemples fonctionnent dès 3.9.*
