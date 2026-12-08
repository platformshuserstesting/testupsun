# testupsun

A small Python program that adds numbers.

## Requirements

- Python 3.8 or later (standard library only, nothing to install)

## Usage

Pass the numbers to add as arguments:

```sh
python3 add_numbers.py 2 3          # 5
python3 add_numbers.py 1.5 2 -0.5   # 3.0
```

With no arguments, whitespace-separated numbers are read from standard input:

```sh
echo "4 5 6" | python3 add_numbers.py   # 15
```

Whole numbers stay integers; any decimal makes the result a float. Input that
is not a number prints a usage error and exits with status 2. Empty input
prints `0`.

The function can also be used from other Python code:

```python
from add_numbers import add

add(1, 2, 3)  # 6
```

## Running the tests

From the repository root:

```sh
python3 -m unittest discover -s tests -t .
```
