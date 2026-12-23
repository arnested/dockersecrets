# dockersecrets

[![Go Reference](https://pkg.go.dev/badge/arnested.dk/go/dockersecrets.svg)](https://pkg.go.dev/arnested.dk/go/dockersecrets)

A Go library that reads Docker secrets into a type that does not show the value
when you print, log or encode it. It has no dependencies.

Docker shows each secret to a container as a file in `/run/secrets`. The library
knows the location, reads the file, and removes the line ending at the end.

## Use the library

```shell
go get arnested.dk/go/dockersecrets
```

```go
password, err := dockersecrets.Read("ms_password")
if err != nil {
    return err
}

fmt.Println(password) // [REDACTED]

login(username, password.Reveal())
```

`Reveal` returns the value as a string. For a binary secret, use `RevealRaw`,
which returns the exact bytes of the file.

Give the secret to the container in your Compose file:

```yaml
services:
  app:
    image: example
    secrets:
      - ms_password

secrets:
  ms_password:
    file: ./ms_password
```

If the container does not run as root, make sure that its user can read the
file.

## Errors and fallbacks

The library looks only in `/run/secrets`. It does not read environment
variables. If you want a fallback, look for `fs.ErrNotExist`, and put the other
value in a `Secret` with `New`:

```go
password, err := dockersecrets.Read("ms_password")
if errors.Is(err, fs.ErrNotExist) {
    password, err = dockersecrets.New(os.Getenv("MS_PASSWORD")), nil
}
```

| Error | Cause |
| --- | --- |
| `fs.ErrNotExist` | There is no secret with this name |
| `fs.ErrPermission` | The process cannot read the file |
| `fs.ErrInvalid` | The name is not a valid path in `/run/secrets` |
| `dockersecrets.ErrEmpty` | The file is empty or has only line endings |

## Command-line packages

Read the secret when the command runs, not in a flag. The value then stays in a
`Secret`, and it is never on the command line, where other users of the computer
can see it.

With [urfave/cli](https://github.com/urfave/cli):

```go
cmd := &cli.Command{
    Name: "sync",
    Action: func(ctx context.Context, cmd *cli.Command) error {
        password, err := dockersecrets.Read("ms_password")
        if err != nil {
            return err
        }

        return sync(ctx, password)
    },
}
```

With [Cobra](https://github.com/spf13/cobra):

```go
cmd := &cobra.Command{
    Use: "sync",
    RunE: func(cmd *cobra.Command, args []string) error {
        password, err := dockersecrets.Read("ms_password")
        if err != nil {
            return err
        }

        return sync(cmd.Context(), password)
    },
}
```

### Secrets as flags in urfave/cli

If you must have a flag, `Source` gives version 3 of urfave/cli the value from
the Docker secret:

```go
&cli.StringFlag{
    Name:    "ms-password",
    Sources: cli.NewValueSourceChain(dockersecrets.Source("ms_password")),
}
```

This has some limits:

- The flag holds the secret as an ordinary string.
- A secret that is empty or not readable looks like a missing secret.
- It is only for string flags. For other types, urfave/cli shows the value in
  the error if it cannot parse it.

## Tests

`ReadFS` reads from a file system that you choose:

```go
secrets := fstest.MapFS{"ms_password": {Data: []byte("correcthorse\n")}}

password, err := dockersecrets.ReadFS(secrets, "ms_password")
```

## Limits

- A `Secret` prevents accidental printing and logging. It does not prevent
  deliberate access.
- The value is in normal Go memory. The library does not lock or erase it, so a
  core dump can contain it.
- A revealed value is an ordinary string. The library cannot protect copies of
  it.
- The process can still read the file in `/run/secrets`.

## License

[MIT](LICENSE.md)
