## Examples

With Go (Build or Run)

Check every 5 seconds until the page is available:

```
$ CGO_ENABLED=1 go run . loop --url https://www.example.com/ -b 5 -c 200
https://www.example.com/ returned 200, as expected (attempt 3)
```

`-d` logs each attempt, and `-t` sets the timeout of a request in seconds (1 by default).

Check once, for example in a script:

```
$ CGO_ENABLED=1 go run . --url https://www.example.com/ -c 404
Error: https://www.example.com/ returned 200, expected 404
```
