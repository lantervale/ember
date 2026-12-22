# What stays

```go
ui := maker{}
ui.Div()
```

```go
css := "width: 1px"
card.Append(ui.Style(css))
```

```diff
- ui.Div()
+ ui.Span()
```
