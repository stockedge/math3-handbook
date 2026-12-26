---
title: ステージV_α
---

第 1 章では、遺伝的に有限な集合を $H_0 \subseteq H_1 \subseteq \dots$ の段階で構築しました。各段階は、前の集合の累乗集合です。 $\omega$ 以降のステージを続けます。限界では、初期のすべての段階を結合します。

::: definition def:cum-stage (累積階層の段階)
**ステージ** $V_\alpha$ (順序数 $\alpha$ ごとに 1 つ) は、超有限再帰によって定義されます。
$$
V_0 = \emptyset, \qquad V_{\alpha + 1} = \mathcal{P}(V_\alpha), \qquad V_\lambda = \bigcup_{\alpha < \lambda} V_\alpha \text{ (極限順序数の場合) \lambda 。
$$ {#eq:cum-stages}
**累積階層**は、順序数 $\alpha$ に対する $x$ と $x \in V_\alpha$ のセットのクラス $V = \bigcup_{\alpha} V_\alpha$ です。
:::

::: lean def:cum-stage
:::

再帰には @prop:tfr-three-cases のように 3 つのケースがあり、@thm:tfr-recursion は @eq:cum-stages を満たすセットのシーケンスを 1 つだけ与えます。各 $V_\alpha$ はセットですが、$V$ はクラスです。セクション 10.2 では、各順序数が含まれるため、セットではないことが示されています。最初の段階は、
$$
V_1 = \{\emptyset\}、\qquad V_2 = \{\emptyset, \{\emptyset\}\}、\qquad V_3 = \{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}, \{\emptyset, \{\emptyset\}\}\} 。
$$
@fig:cum-small-stages は、これらのステージのメンバーをツリーとして描画します。

::: figure fig:cum-small-stages {fig=f3-cum-small-stages width=0.9}
$V_1$、$V_2$、$V_3$ のメンバーをツリーとして表示します。セットはノードであり、そのメンバーはその下にぶら下がっています。空のセットは単一のノードです。各ステージには前のステージの木が含まれており、新しい木には色が付きます。
:::

::: proposition prop:cum-stage-transitive (ステージは推移的で成長します)
すべての順序数 $\alpha$ および $\beta$ の場合:

1. $V_\alpha$ は推移的です。
2. $\beta \le \alpha$の場合は$V_\beta \subseteq V_\alpha$。
3. $\beta < \alpha$の場合は$V_\beta \in V_\alpha$。
:::

::: proof
パート 1 とパート 2 を $\alpha$ (@thm:tfr-induction) の帰納法によって一緒に証明します。 $\alpha = 0$ の場合、$V_0$ は空であるため、両方が成立します。

$\alpha = \gamma + 1$ にしましょう。 $y \in x \in V_{\gamma + 1}$にしましょう。次に、$x \subseteq V_\gamma$、つまり $y \in V_\gamma$、$V_\gamma$ が推移的であるため、$y \subseteq V_\gamma$ となります。したがって、$y \in \mathcal{P}(V_\gamma) = V_{\gamma + 1}$ および $V_{\gamma + 1}$ は推移的です。同じ引数は、各 $y \in V_\gamma$ が $V_{\gamma + 1}$ 内にあるため、$V_\gamma \subseteq V_{\gamma + 1}$ であることを示しています。 $\gamma$ のパート 2 では、各 $\beta \le \alpha$ に $V_\beta \subseteq V_\alpha$ が与えられます。

$\alpha$を限界とする。推移集合の和集合は推移的であるため、$V_\alpha$ は推移的です。 $V_\beta$ と $\beta < \alpha$ はそれぞれ、ユニオン内のセットの 1 つであるため、$V_\beta \subseteq V_\alpha$ になります。

パート 3 については、$\beta < \alpha$ とします。その後、パート 2 で $V_\beta \in \mathcal{P}(V_\beta) = V_{\beta + 1}$、$V_{\beta + 1} \subseteq V_\alpha$ となります。
:::

::: lean prop:cum-stage-transitive
:::

最初のステージは第 1 章のセット $H_n$ です。再帰は同じです。したがって、$V_\omega = \bigcup_n H_n$ は、遺伝的に有限な集合 (@def:zfc-hereditarily-finite) の集合 $\mathrm{HF}$ です。 @thm:zfc-ackermann は、これらのセットを自然数でコード化します。$x$ のコードは、$x$ のメンバー $y$ に対する $2^{c(y)}$ の合計です。このコーディングでは、$V_n$ は $|V_n|$ 以下のコードのセットです。

::: proposition prop:cum-stage-sizes (ステージの大きさ)
$t(0) = 0$ と $t(n + 1) = 2^{t(n)}$ とします。次に、各 $n \in \omega$ の $|V_n| = t(n)$、および $V_n$ のメンバーのコードは $0, 1, \dots, t(n) - 1$ になります。したがって、$|V_n|$ は $n \le 5$ の $0, 1, 2, 4, 16, 65536$ になります。ステージ $V_\omega$ は可算であり、各順序数 $\alpha$ の $|V_{\omega + \alpha}| = \beth_\alpha$ です。
:::

::: proof
$m$ メンバーを含むセットには $2^m$ サブセットがあるため、帰納法により $|V_{n+1}| = 2^{|V_n|}$、および $|V_n| = t(n)$ になります。コードには誘導も使用します。 $V_{n+1}$ のメンバーは、$V_n$ のサブセットです。それらのコードは、$2^c$ と $c < t(n)$ の個別のべき乗の合計であり、$2^{t(n)} = t(n + 1)$ より下の数値です。ステージ $V_\omega$ は有限集合の可算和集合であり、アッカーマン コードではそのメンバーをコード $0, 1, 2, \dots$ のセットとしてリストします。したがって、$V_\omega$ は可算であり、証明には選択肢がありません。次に、$|V_{\omega + 1}| = 2^{\aleph_0} = \beth_1$、そして最後の主張は、$\alpha$ と @def:crd-beth の帰納法によって続きます。 @exr:cum-v-omega-countable が詳細を尋ねます。
:::

::: lean prop:cum-stage-sizes
:::

サイズは $2$ の力の塔として成長します。サイズ自体が 1 枚の画像に対して離れすぎているため、@fig:cum-stage-sizes は $\log_2 \log_2 |V_n|$ をプロットします。ステージ $V_6$ には $2^{65536}$ メンバーがいます。これは 19729 桁の 10 進数です。

::: figure fig:cum-stage-sizes {fig=f3-cum-stage-sizes width=0.7}
$2 \le n \le 5$ のサイズ $|V_n|$ は、$\log_2 \log_2 |V_n|$ としてプロットされます。最初の値 $0$ の後、値 $1, 2, 4$ は各ステップで 2 倍になるため、このスケールではタワー $4, 16, 65536$ は各ステップで $2$ 倍に増加します。
:::

@prop:cum-stage-sizes の証明もアルゴリズムです。これには、$V_n$ のメンバーから $V_{n+1}$ のメンバーのコードがリストされています。$V_n$ の各サブセットには 1 つのコードが与えられます。

::: algorithm alg:cum-stage (ステージ$V_n$のコード)
1. 入力: 数値 $n \le 5$
2. $v \gets$ 空のリスト
3. $n$ 回繰り返します:
4. | $w \gets$ 空のリスト
5. |リスト $v$ の各サブセット $s$ について:
6. | | $\sum_{m \in s} 2^m$ を $w$ に追加
7. | $v \gets w$、昇順
8. 出力$v$
:::

パッケージ `examples/F3/hfset` には第 1 章のアッカーマン コードが含まれており、この章ではそれにファイルを追加します。 $v$ のサブセットは、$v$ の位置に対するビット マスクです。

```go file=examples/F3/hfset/cum.go region=stage
v := []uint64{} // V_0 is the empty set
for k := 0; k < n; k++ {
    next := make([]uint64, 0, 1<<len(v))
    for mask := uint64(0); mask < 1<<len(v); mask++ { // each subset of V_k
        var c uint64
        for i, m := range v {
            if mask>>i&1 == 1 {
                c |= 1 << m // the member with code m is in the subset: add 2^m
            }
        }
        next = append(next, c)
    }
    sort.Slice(next, func(i, j int) bool { return next[i] < next[j] })
    v = next // V_(k+1) = P(V_k)
}
```

テストでは、$V_n$ に $n \le 5$ のコード $0, 1, \dots, t(n) - 1$、つまり $|V_5| = 65536$ があることが確認されます。 $n = 6$ の場合、コードは機械語に収まりません。

::: check chk:cum-stages
1. $\{\{\{\emptyset\}\}\}$は$V_3$にありますか？ $V_4$で？そのアッカーマン暗号とは何でしょうか？
2. $V_3$ のメンバーで $V_2$ にいないのは誰ですか?
3. $V_\omega$ が $V_\omega$ のメンバーではないのはなぜですか?
:::
