---
title: 単純なセット
---

すべてのクリエイティブ セットは $K$ のコピーです。ポストは決定不可能な c.e. を探しました。クリエイティブではないセット。その補数は無限でなければなりませんが、無限の c.e. を保持するには薄すぎます。セット。

::: definition def:tdeg-simple (シンプルセット)
A.E. $\overline{S}$ が無限で、$\overline{S}$ に無限が含まれていない場合、set $S$ は **単純** です。セット。同様に、$\overline{S}$ は無限であり、$S$ はすべての無限の $W_e$ を満たします。
:::

::: lean def:tdeg-simple
:::

単純な集合は決定不可能です。もしそうであれば、$\overline{S}$ は無限の c.e. になります。 $\overline{S}$内に設定します。 $W_{e, s}$ を、$P_e$ が $s$ ステップ内の $x$ で停止するような $x < s$ のセットとする。 $x$ごとに、$e$、$x$、$s$で「$x \in W_{e, s}$」が決定可能です。また、$W_{e, s} \subseteq W_{e, s + 1}$、および $W_e$ は、$W_{e, s}$ の結合です。

::: algorithm alg:tdeg-simple (ポストのシンプルセット)
入力: 実行するステージの数。開始時は $S = \emptyset$ であり、$e$ は動作していません。

1. 段階 $s = 1, 2, \dots$ では、アクションを起こしていない $e < s$ ごとに、$2e < x$ を持つ $x$ が $W_{e, s}$ にある場合、そのような $x$ を最も少ないものを $S$ に入れます。その後、$e$が行動しました。
:::

```go file=examples/F5/priority/simple.go region=pick
for x := 2*e + 1; x < s; x++ {
    if InW(progs[e], x, s) {
        picks = append(picks, Pick{E: e, X: x, Stage: s})
        done[e] = true
        break
    }
}
```

::: theorem thm:tdeg-post-simple (Post) {lean="none: the proof is long and is left to a later pass"}
@alg:tdeg-simple によって構築されたセット $S$ は、すべてのステージで実行され、シンプルです。
:::

::: proof
$S$ は c.e.: ステージは計算であり、$S$ はステージが入力する数値のセット (@thm:cenum-equivalent-forms) です。各 $e$ は $S$ に最大 1 つの数値を入れますが、その数値は $2e$ より大きくなります。したがって、$S \cap \{ 0, \dots, 2e \}$ の数値は $e' < e$ から来ており、最大でも $e$ 個あります。したがって、すべての $e$ について、$2e + 1$ 番号 $0, \dots, 2e$ のうちの少なくとも $e + 1$ が $\overline{S}$ にあり、$\overline{S}$ は無限になります。 $W_e$ を無限大とします。メンバー $x > 2e$ と、一部の $s$ の $x \in W_{e, s}$ があります。つまり、$e$は$s$以前のステージで動作し、$W_e$のメンバーを$S$に入れます。したがって、$S$ は $W_e$ と一致します。
:::

@fig:tdeg-simple は、$P_0, \dots, P_4$ の代わりに `PostList` の 5 つのプログラムを使用した、$40$ ステージの `Simple` の実行を示しています。 $W_0 = \mathbb{N}$ は $2$ ステージで $1$ を放棄します。 $W_2$ (偶数) は、`HaltsIfEven` が $10$ ステップ後の $6$ で停止するため、$10$ ステージで $6$ を放棄します。奇数の $W_4$ は、$14$ ステージで $9$ を放棄します。 $W_1 = \emptyset$ と $W_3 = \{ 0, 1, 2, 3 \}$ には $2e$ より上のメンバーが存在せず、何も譲りません。

::: figure fig:tdeg-simple {fig=f5-tdeg-simple width=1.0}
$40$ ステージの `Simple` の実行。行 $e$ は、$16$ の下の $W_e$ のメンバーをマークし、バーは $2e$ をマークします。丸数字は$e$が$S$に入れるメンバー、ステージ付きです。こちらは$S = \{ 1, 6, 9 \}$。
:::

::: proposition prop:tdeg-simple-not-creative (Simple sets are not creative) {lean="none: the proof is long and is left to a later pass"}
生産的な集合には無限の ce があります。サブセット。したがって、単純なセットは創造的ではなく、@thm:tdeg-myhill-creative では m-complete ではありません: $K \not\le_m S$。
:::

::: proof
$p$ を $Y$ に対して生産的とし、@lem:tdeg-injective と同様に $g$ と $W_{g(e)} = W_e \cup \{ p(e) \}$ を取り、$e_0$ を空セットのインデックスとします。次に、$W_{e_0} \subseteq Y$ となるため、$k \in \mathbb{N}$ の値 $p(g^k(e_0))$ は個別であり、$Y$ 内にあります。それらは無限の ce を形成します。セット（@thm:cenum-equivalent-forms）。 $S$ が単純な場合、$\overline{S}$ にはそのようなサブセットがないため、$\overline{S}$ は生産的ではありません。
:::

したがって、単純な集合 $S$ は決定不可能であり、$\deg_m(S) < \deg_m(K)$ となります。これにより、チューリング還元に関するポストの質問は未解決のままになります。

::: remark rem:tdeg-post-problem (ポストの問題)
C.Eはありますか？ $A$を$\emptyset <_T A <_T K$で設定しますか?シンプルさでそれが決まるわけではありません。セットには、いくつかの単純なセット [@soare1987] のチューリング次数があり、したがって、いくつかの単純な $S$ の場合は $K \equiv_T S$ になります。同じ目的のための、ポスト定義のより薄い種類の補完物 [@post1944]。その答えは 1956 年と 1957 年に新しい方法 (@sec:tdeg-friedberg-muchnik) によって得られました。
:::

::: check chk:tdeg-simple
1. 有限集合は単純ですか?
2. @fig:tdeg-simple で、なぜ $W_2$ は $2$ または $4$ を放棄しないのですか?
3. 単純集合と有限集合の結合は単純ですか?
:::
