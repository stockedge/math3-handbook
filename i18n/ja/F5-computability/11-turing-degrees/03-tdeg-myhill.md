---
title: マイヒルの同型定理
---

$1$ に相当する 2 つのセットは、番号の名前変更のみが異なり、名前変更は計算可能です。その証拠は、順序の代わりに削減が行われた F2 (@thm:dfn-cantor) の前後です。

$A$ から $B$ への *計算可能な同型* は、すべての $x$ に対する $x \in A \iff h(x) \in B$ を含む計算可能な全単射 $h \colon \mathbb{N} \to \mathbb{N}$ です。その逆も計算可能です。$h^{-1}(y)$ を見つけるには、$h(x) = y$ を使用して $x$ を検索します。

::: theorem thm:tdeg-myhill-isomorphism (Myhill's isomorphism theorem) {lean="none: the proof builds the isomorphism by a back and forth construction, and it is long"}
$A \le_1 B$ と $B \le_1 A$ の場合、$A$ から $B$ までの計算可能な同型が存在します。
:::

::: proof
$f$ を $A$ から $B$ への 1 対 1 の縮約とし、$g$ を $B$ から $A$ の 1 つとします。ドメイン内の各 $x$ に対して、有限単射マップ $h_0 \subseteq h_1 \subseteq \cdots$ と $x \in A \iff h_k(x) \in B$ を構築します。 $h_0 = \emptyset$にしましょう。

*4 つ目。* ステップ $2n + 1$ で、$x$ を $h = h_{2n}$ の領域外の最小の数値とします。 $x_0 = x$と$y_0 = f(x_0)$を設定します。 $y_j$ が $h$ の範囲内にある場合は、$x_{j + 1} = h^{-1}(y_j)$ および $y_{j + 1} = f(x_{j + 1})$ とします。各 $j$、$x \in A \iff y_j \in B$: $f$ は縮小であるため、これは $j = 0$ にも当てはまり、$y_j \in B \iff x_{j + 1} \in A \iff y_{j + 1} \in B$ は $h$ と $f$ のプロパティによって決まります。 $x_0, x_1, \dots$ という数字は区別されます。それ以外の場合は、最小の $j$ と $x_j = x_i$ を組み合わせて、一部の $i < j$ を取得します。次に、$i \ge 1$ です。$x_0$ はドメインの外にあり、$x_j$ はドメイン内にあるためです。したがって、$j$ の選択に対して、$f$ は単射法であるため、$y_{i - 1} = h(x_i) = h(x_j) = y_{j - 1}$、および $x_{i - 1} = x_{j - 1}$ になります。 $h$ の領域は有限であるため、一部の $y_m$ は範囲外になります。 $h_{2n + 1} = h \cup \{ (x, y_m) \}$にしましょう。

*戻る* ステップ $2n + 2$ で、$h_{2n + 1}$ の範囲外の最小の番号について、$B$、$A$、$g$、および $h^{-1}$ についても同じ操作を行います。

$h$ を $h_k$ の和集合とします。 @thm:dfn-cantor と同様に、ステップ $2n + 1$ は $0, \dots, n$ をドメインに配置し、ステップ $2n + 2$ は $0, \dots, n$ を範囲に配置します。したがって、$h$ は $x \in A \iff h(x) \in B$ との全単射です。これは計算可能です。$h(x)$ を見つけるには、ステップ $2x + 1$ までのステップを実行します。
:::

4 番目のステップはチェーンに従います。 Go では、$h$ の逆の `inv` を使用すると、次のようになります。

```go file=examples/F5/priority/simple.go region=forth
y := f(x)
chain := []int{y}
for {
    x1, used := inv[y]
    if !used {
        break
    }
    y = f(x1) // h(x1) was the old y; now y = f(x1), and x1 ∈ A ⟺ y ∈ B ⟺ x ∈ A
    chain = append(chain, y)
}
```

$A$ を偶数、$B$ を $3$ の倍数とします。マップ `F`、$f(x) = x + \lfloor x / 2 \rfloor$、および `G`、$3 \mid y$ の場合は $g(y) = 2y$、それ以外の場合は $g(y) = 2y + 1$ は 1 対 1 の縮小です。 @fig:tdeg-back-and-forth は、`BackForth` の最初の $10$ ステップを示します。ステップ $2$ が $h(3) = 1$ と一致したため、ステップ $3$ で値 $f(1) = 1$ が取得されます。したがって、チェーンは $f(3) = 4$、$h(1) = 4$ と続きます。

::: figure fig:tdeg-back-and-forth {fig=f5-tdeg-back-and-forth width=1.0}
偶数の `BackForth` の最初の $10$ ステップ (上、網掛け) および $3$ の倍数 (下、網掛け)。実線は前方のステップ、破線は後方のステップであり、各線にはステップ番号が付いています。ステップ $3$ は、チェーン $f(1) = 1 = h(3)$、$f(3) = 4$ に続きます。
:::

::: proposition prop:tdeg-creative-iso (All creative sets are copies of $K$) {lean="none: the proof needs Myhill's theorems, which this library has not stated yet"}
すべてのクリエイティブ セットは、計算上、$K$ と同形です。特に、これは $K_0$ と $\mathrm{Thm}_T$ または @prop:tdeg-theory-creative に当てはまります。
:::

::: proof
$C$ にクリエイティブになってもらいましょう。次に、@thm:tdeg-myhill-creative による $K \le_1 C$、および $C$ は c.e. であるため、$C \le_1 K$ となります。 (@exr:rice-k-complete)。 @thm:tdeg-myhill-isomorphismを適用します。
:::

::: check chk:tdeg-myhill
1. 偶数から奇数までの計算可能な同型写像を見つけます。
2. 4 番目のステップで $f$ が単射的である必要があるのはなぜですか?
3. $\{ 0 \}$ と $\{ 0, 1 \}$ は計算上同型ですか?
:::
