# cronnext-cli

A small Go CLI that prints the next run times for a five-field cron expression. It is meant for checking schedules before you install them on a server.

## Quick start

```sh
go run . 0,15,30,45 --count 5
```

```text
2024-03-04 10:15 UTC
2024-03-04 10:30 UTC
2024-03-04 10:45 UTC
2024-03-04 11:00 UTC
2024-03-04 11:15 UTC
```

Clone the repository with `git clone https://github.com/ibima/cronnext-cli` if you want to build a local binary.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--count` | `5` | Number of upcoming run times to print. |
| `--from` | now | Start time in RFC3339 format, for example `2024-03-04T10:07:00Z`. |

The expression is passed as the only positional argument.

## Expression format

Five fields separated by spaces: minute, hour, day of month, month, day of week.

- `*` matches every value.
- `5` matches one value.
- `1-5` matches a range.
- `*/15` matches every 15th value.
- `1,15,30` matches a list.

Day of week uses `0` or `7` for Sunday. When both day fields are restricted, a day matches if either field matches, following standard cron behaviour.

## Exit codes

- `0`: run times printed.
- `1`: no matching run was found within five years.
- `2`: invalid flags or expression.

## Tests

```sh
go test ./...
```

## Limitations

Seconds and year fields are not supported. The planner searches at most five years ahead, which keeps the loop bounded for impossible dates such as February 31.
