# slicesx

Small helpers for working with slices and maps in my Go projects. Zero external dependencies.

I just prefer reading `slicesx.Filter(users, isActive)` instead of writing the same loop with an `if` and an `append` everywhere.

And sometimes I just want to clean a list of texts (trim, drop the empty ones, drop the repeated ones) without having to think about it every single time.

Yes, I know the standard library has `slices`, and I use it inside some of these functions. These are just the bits I kept writing myself xD.

I'll add more functions when I need them, change names if I don't like them and probably remove some of them too.

I usually say, make the repetitive easy to read, so what matters has room to stand out.

## Install

```bash
go get github.com/EndikaRamos/slicesx
```

## Usage

```go
import "github.com/EndikaRamos/slicesx"

names := slicesx.Map(users, func(u User) string { return u.Name })
active := slicesx.Filter(users, func(u User) bool { return u.Active })
admins := slicesx.Count(users, func(u User) bool { return u.Admin })
user, found := slicesx.Find(users, func(u User) bool { return u.ID == id })

tags = slicesx.AppendUnique(tags, "go", "cli")
ids = slicesx.SortUnique(ids)
ordered := slicesx.SortBy(users, func(u User) string { return u.Name })

hosts := slicesx.CleanTexts([]string{" a.com ", "", "a.com"}) // ["a.com"]
labels = slicesx.CleanTextMap(labels)
```

A couple of things to keep in mind:

- `SortUnique` sorts your slice in place, so use the returned value.
- `SortBy` returns a new sorted slice without modifying the original.
- `CleanTextMap` modifies your map, and returns `nil` if nothing is left in it.
- `Map`, `Filter` and `CleanTexts` return `nil` when there's nothing to return.

Want to know more? Just read the code, it's not that complicated.

It's a personal tool, if you find it useful, use it. If not, just don't.

## License

MIT
