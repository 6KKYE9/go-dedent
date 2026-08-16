# go-dedent

写多行字符串（尤其是嵌在代码里的 SQL、HTML、help 文本）时，缩进总跟周围代码打架。这个工具把每一行公共的前导空白去掉，让文本块可以随代码一起缩进，输出时又恢复成顶格。

规则：只看非空行算"最少缩进"，空行不参与但保留；删掉的是字符数层面的前导空格和 tab（不把 tab 折算成几个空格，所以混用时要小心）。

## 装

```bash
go build -o dedent ./cmd/dedent
```

## 用

```bash
cat <<'EOF' | ./dedent
    SELECT *
      FROM users
    WHERE id = 1
EOF
# SELECT *
#   FROM users
# WHERE id = 1
```

## 当库用

```go
import "dedent"

dedent.Dedent("    a\n      b\n    c")
// "a\n  b\nc"
```

## License

MIT
