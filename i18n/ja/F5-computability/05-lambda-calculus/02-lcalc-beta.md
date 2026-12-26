---
title: 「β還元」
---

項は、その抽象化を引数に一度に 1 つずつ適用することによって計算します。

::: definition def:lcalc-beta (β還元)
**redex** は $(\lambda x.\, M) N$ 形式の用語であり、その契約は $M[N/x]$ です。 $P$ という用語は、$Q$ が 1 つの redex をその契約書に置き換えた $P$ である場合、1 ステップで $Q$ に短縮され、$P \to_\beta Q$ と書かれます。 **β リダクション** $P \twoheadrightarrow_\beta Q$ は、$\to_\beta$ の帰納的および推移的閉包です。$Q$ は、0 個以上のステップで $P$ から到達します。 β変換 $P =_\beta Q$ は、$\to_\beta$ を含む最小同値関係です。
:::

::: lean def:lcalc-beta
:::

Redex は、$\lambda$ の下であっても、$P$ のどこにでも配置できます。したがって、$(\lambda x.\, x x) a \to_\beta a a$、および $2$ ステップの $(\lambda x y.\, x) a b \to_\beta (\lambda y.\, a) b \to_\beta a$。

複数の冗長性を持つ用語には、複数の冗長性があります。 @fig:lcalc-reduction-graph は、$(\lambda x.\, x x)((\lambda y.\, y) z)$ が帰着するすべての項を描画します。外側の Redex を縮小すると、最初に内側の Redex がコピーされ、次にそれを 2 回縮小する必要があります。

::: figure fig:lcalc-reduction-graph {fig=f5-lcalc-reduction-graph width=1.0}
左: $6$ 項と $7$ ステップを含む、$(\lambda x.\, x x)((\lambda y.\, y) z)$ の削減グラフ。通常の順序 (左側のパス) では、$3$ ステップから $z z$ までのステップを実行し、適用順序では $2$ のステップを実行します。右: $\Omega = (\lambda x.\, x x)(\lambda x.\, x x)$ はそれ自体にのみ減少し、$(\lambda x.\, y)\, \Omega$ は通常の順序で 1 ステップで $y$ に到達しますが、適用順序では $\Omega$ が永久に減少します。
:::

## 標準形

::: definition def:lcalc-normal-form (β正規形)
用語に redex が含まれていない場合、用語は **β-正規形式** になります。 $M$ という項は、$M \twoheadrightarrow_\beta N$ と $N$ がβ正規形の場合、正規形 $N$ になります。
:::

::: lean def:lcalc-normal-form
:::

標準形式の用語は、$\lambda f x.\, f (f x)$ や $x (\lambda y.\, y)$ など、完成した結果です。すべての用語にあるわけではありません。用語
$$ \Omega = (\lambda x.\, x x)(\lambda x.\, x x) $$ {#eq:lcalc-omega}
はそれ自体の唯一の縮小であるため、その縮小は無限ループのように永遠に続きます。正規形の項でも無限の縮約が存在する可能性があります。$(\lambda x.\, y)\, \Omega$ は 1 ステップで $y$ を与えるか、それ自体を何度も繰り返します。

## 戦略

戦略は契約する redex を選択します。 2本が標準です。

- *通常の順序* では、左端の最も外側の Redex、つまり引数の前で最も左から始まる関数が収縮されます。
- *適用順序* は、他の redex: 関数の前の引数を含まない redex の左端を縮小します。

@fig:lcalc-reduction-graph はそれらを比較します。通常の順序はいくつかの点で遅くなりますが、正規形式が存在する場合は必ずそれを見つけます (@thm:lcalc-standardization)。

::: algorithm alg:lcalc-reduce (削減の一歩)
入力: 用語 $t$ と戦略 (通常または適用)。出力: 1 ステップ後の項、または $t$ が β 正規形の場合の「正規」。

1. $t = \lambda x.\, M$ および $M$ が $M'$ にステップする場合、$\lambda x.\, M'$ を返します
2. $t = P Q$ の場合、戦略は通常です。 $P = \lambda x.\, M$ の場合、$M[Q/x]$ を返します。
3. $t = P Q$ の場合、$P$ で 1 つのステップを試し、次に $Q$ で 1 つのステップを試し、最初に成功したステップを返します。
4. $t = P Q$ および $P = \lambda x.\, M$ の場合、$M[Q/x]$ を返します
5. return "normal": $t$ は変数、または大文字と小文字が適用されません
:::

```go file=examples/F5/lambda/reduce.go region=reduce
// Step contracts one redex of t, chosen by s, and reports false when t is
// in β-normal form. A redex is a term (λx. M) N, and its contractum is M
// with N for x.
func Step(t *Term, s Strategy) (*Term, bool) {
    switch t.Kind {
    case KLam:
        if b, ok := Step(t.F, s); ok {
            return Lam(t.Name, b), true
        }
    case KApp:
        if s == Normal && t.F.Kind == KLam {
            return inst(t.F.F, 0, t.A), true
        }
        if f, ok := Step(t.F, s); ok {
            return App(f, t.A), true
        }
        if a, ok := Step(t.A, s); ok {
            return App(t.F, a), true
        }
        if t.F.Kind == KLam {
            return inst(t.F.F, 0, t.A), true
        }
    }
    return t, false
}
```

`Normalize` は限界までステップを繰り返します。用語が正規形 (@exr:lcalc-undecidable) であるかどうかを決定するプログラムはないため、制限が必要です。

::: check chk:lcalc-beta
1. $(\lambda x y.\, y x) a (\lambda z.\, z)$ を通常の形式に還元し、歩数を数えます。
2. $\lambda x.\, x x$、$x (\lambda y.\, y)\, z$、$\lambda x.\, (\lambda y.\, y) x$ のどれが β 正規形ですか?
:::
