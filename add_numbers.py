#!/usr/bin/env python3
"""Add numbers together and print the sum.

Numbers are taken from the command-line arguments. When no arguments are
given, whitespace-separated numbers are read from standard input instead.

Examples:
    python3 add_numbers.py 2 3          # prints 5
    python3 add_numbers.py 1.5 2 -0.5   # prints 3.0
    echo "4 5 6" | python3 add_numbers.py   # prints 15
"""

import argparse
import math
import sys


def add(*numbers):
    """Return the sum of the given numbers (0 when none are given)."""
    return sum(numbers)


def parse_number(text):
    """Parse text as an int if possible, otherwise as a float.

    Raises ValueError if the text is not a number.
    """
    try:
        return int(text)
    except ValueError:
        # An integer-looking string can still fail int() (for example, it
        # exceeds Python's integer string-length limit). Don't silently turn
        # it into an inexact float; report it as invalid instead.
        if text.strip().lstrip("+-").replace("_", "").isdigit():
            raise
        value = float(text)
        # Reject nan, inf and literals that overflow to inf (e.g. 1e400).
        if not math.isfinite(value):
            raise ValueError("not a finite number: {!r}".format(text))
        return value


# argparse uses the type function's name in its error messages.
parse_number.__name__ = "number"


def build_parser():
    parser = argparse.ArgumentParser(
        description=(
            "Add numbers and print the sum. With no arguments, "
            "whitespace-separated numbers are read from standard input."
        )
    )
    parser.add_argument(
        "numbers",
        nargs="*",
        type=parse_number,
        help="numbers to add (integers or decimals, may be negative)",
    )
    return parser


def main(argv=None):
    parser = build_parser()
    args = parser.parse_args(argv)

    numbers = args.numbers
    if not numbers:
        numbers = []
        for token in sys.stdin.read().split():
            try:
                numbers.append(parse_number(token))
            except ValueError:
                parser.error("invalid number from stdin: {!r}".format(token))

    print(add(*numbers))
    return 0


if __name__ == "__main__":
    sys.exit(main())
