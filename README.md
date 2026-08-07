# gcdlcm-cli

A small Go command-line utility for the greatest common divisor and least common multiple of integer lists. Each list is folded with Euclid's algorithm; signs are ignored.

Build and run:

```sh
git clone https://github.com/Gu8Bb/gcdlcm-cli && cd gcdlcm-cli
go run . 12 18 24
```

Output:

```text
gcd=6
lcm=72
```

With no arguments, or with `--stdin`, integers are read from standard input using a `bufio.Scanner`. `-h` and `--help` print usage.

Tests: `go test ./...`
