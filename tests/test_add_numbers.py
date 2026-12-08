import contextlib
import io
import unittest
from unittest import mock

from add_numbers import add, main, parse_number


class AddTests(unittest.TestCase):
    def test_integers(self):
        self.assertEqual(add(1, 2, 3), 6)

    def test_floats(self):
        self.assertAlmostEqual(add(1.5, 2.25), 3.75)

    def test_negatives(self):
        self.assertEqual(add(5, -7), -2)

    def test_empty(self):
        self.assertEqual(add(), 0)


class ParseNumberTests(unittest.TestCase):
    def test_integer(self):
        value = parse_number("42")
        self.assertEqual(value, 42)
        self.assertIsInstance(value, int)

    def test_negative_integer(self):
        self.assertEqual(parse_number("-3"), -3)

    def test_float(self):
        value = parse_number("2.5")
        self.assertEqual(value, 2.5)
        self.assertIsInstance(value, float)

    def test_invalid(self):
        with self.assertRaises(ValueError):
            parse_number("abc")

    def test_non_finite_rejected(self):
        for text in ("nan", "inf", "-inf", "Infinity", "1e400", "-1e400"):
            with self.subTest(text=text):
                with self.assertRaises(ValueError):
                    parse_number(text)

    def test_huge_integer_is_never_parsed_as_float(self):
        # Python 3.11+ refuses int() on very long digit strings; that must be
        # an error rather than a silent, inexact float such as inf.
        text = "9" * 5000
        try:
            value = parse_number(text)
        except ValueError:
            return
        self.assertIsInstance(value, int)


class MainTests(unittest.TestCase):
    def run_main(self, argv, stdin_text=""):
        out = io.StringIO()
        with mock.patch("sys.stdin", io.StringIO(stdin_text)):
            with contextlib.redirect_stdout(out):
                code = main(argv)
        return code, out.getvalue()

    def test_integer_arguments(self):
        self.assertEqual(self.run_main(["2", "3"]), (0, "5\n"))

    def test_float_and_negative_arguments(self):
        self.assertEqual(self.run_main(["1.5", "2", "-0.5"]), (0, "3.0\n"))

    def test_invalid_argument_exits_2(self):
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            with self.assertRaises(SystemExit) as cm:
                self.run_main(["2", "abc"])
        self.assertEqual(cm.exception.code, 2)
        self.assertIn("abc", err.getvalue())

    def test_reads_stdin_when_no_arguments(self):
        self.assertEqual(self.run_main([], "4 5\n6\n"), (0, "15\n"))

    def test_empty_stdin_prints_zero(self):
        self.assertEqual(self.run_main([], ""), (0, "0\n"))

    def test_invalid_stdin_exits_2(self):
        err = io.StringIO()
        with contextlib.redirect_stderr(err):
            with self.assertRaises(SystemExit) as cm:
                self.run_main([], "1 two 3")
        self.assertEqual(cm.exception.code, 2)
        self.assertIn("two", err.getvalue())


if __name__ == "__main__":
    unittest.main()
