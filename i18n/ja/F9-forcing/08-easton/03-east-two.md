---
title: 二人の枢機卿とその命令
---

$M$ で GCH を true とします。 $2^{\aleph_0} = \aleph_3$ と $2^{\aleph_1} = \aleph_5$ が同じ基数を持つ拡張機能が必要です。 2 つの値のそれぞれにポセットがあるため、2 回強制法します。どちらが先ですか?小さい基軸 $\aleph_0$ から始めるのが自然に見えます。試してみましょう。

## まずは実物

*ステップ 1.* $\mathbb{P}_0 = \operatorname{Fn}(\omega_3 \times \omega, 2)$ とし、$G_0$ を $M$ ではなく $\mathbb{P}_0$ 上で汎用的にします。 @thm:east-one と $\kappa = \aleph_0$ および $\lambda = \aleph_3$ により、モデル $M[G_0]$ は $M$ の基数を持ち、次の条件を満たします。
$$ 2^{\aleph_0} = 2^{\aleph_1} = 2^{\aleph_2} = \aleph_3 , \qquad 2^{\aleph_3} = \aleph_4 , \qquad 2^{\aleph_4} = \aleph_5 . $$

*ステップ 2.* 次に、$\omega_1$ の $\aleph_5$ サブセットが必要になります。 $M[G_0]$ では、ポーズセット $\operatorname{Fn}(\omega_5 \times \omega_1, 2, \omega_1)$ を取ります。その条件は可算であり、0 と 1 の可算シーケンスが $2^{\aleph_0} = \aleph_3$ あります。これが @ex:pcar-lost の状況です。ジェネリック関数の最初の行は、$2^\omega \cap M[G_0]$ のすべてのシーケンスで実行されます。したがって、$\omega_1$ ステップで $\aleph_3$ 実数がリストされ、基数 $\aleph_2$ と $\aleph_3$ は失われます。

他の順序では何も問題は起こりません。次の命題は、何が起こるかを正確に示しています。そのステートメントと証明では、$\omega_n$ は常に順序数 $\omega_n^M$ です。

::: proposition prop:east-order (2つのステップの順序)
$M$、$\mathbb{P}_0 = \operatorname{Fn}(\omega_3 \times \omega, 2)$、および $\mathbb{P}_1 = \operatorname{Fn}(\omega_5 \times \omega_1, 2, \omega_1)^M$ で GCH が true であるとします。

1. *実数が最初です。* $G_0$ を $M$ よりも $\mathbb{P}_0$ でジェネリックにし、$\mathbb{Q} = \operatorname{Fn}(\omega_5 \times \omega_1, 2, \omega_1)^{M[G_0]}$ で、$K$ を $M[G_0]$ よりも $\mathbb{Q}$ でジェネリックとします。この場合、$M[G_0][K]$ の基数は、$\omega_2$ と $\omega_3$ を除く $M$ の基数になります。 $M[G_0][K]$ では、順序数 $\omega_4$ は 2 番目の不可算基数で、$\omega_5$ は 3 番目で、$2^{\aleph_0} = \aleph_1$ と $2^{\aleph_1} = \aleph_3$ は true です。
2. *最初に $\omega_1$ のサブセット。* $H$ を $M$ よりも $\mathbb{P}_1$ でジェネリックにし、$G$ を $M[H]$ よりも $\mathbb{P}_0$ でジェネリックとします。次に、$M$ と $M[H][G]$ は同じ基数と共同ファイナリティを持ちます。 $M[H][G]$には、$2^{\aleph_0} = \aleph_3$と$2^{\aleph_1} = 2^{\aleph_2} = 2^{\aleph_3} = 2^{\aleph_4} = \aleph_5$があります。
:::

::: proof
*パート 1、枢機卿* モデル $M[G_0]$ について作業します。そこでは、$\mathbb{Q}$ は $\omega_1$ であり、@lem:pcar-fn-closed によって閉じられます。したがって、$\omega_1$ は保存され、新しい実数は存在しません。 $g_0 : \omega_1 \to 2$ を $\bigcup K$ の最初の行とします。 $x \in 2^\omega \cap M[G_0]$にしましょう。条件は可算であるため、極限順序 $\gamma < \omega_1$ の $\gamma + n$ の位置にある行 $0$ に $x$ を書き込む条件に拡張できます。したがって、そのような各 $x$ は、一部の $\gamma$ では $(g_0(\gamma + n))_{n \in \omega}$ になります。これにより、$M[G_0][K]$ では、$\omega_1$ のサブセットから $2^\omega \cap M[G_0]$ へのマップが得られます。 $M[G_0]$では、このセットのサイズは$\omega_3$です。したがって、$\omega_2$ と $\omega_3$ のサイズは $M[G_0][K]$ の $\aleph_1$ となり、失われます。

$M[G_0]$ には $2^{<\omega_1} = \aleph_3$ があります。 @cor:pcar-fn により、ポーズセット $\mathbb{Q}$ は $\omega_4$ チェーン条件を持ち、@thm:pcar-cc により、$\omega_4$ 以降のすべての基数が保存されます。したがって、正確には $\omega_2$ と $\omega_3$ が失われます。

*パート 1、力。* $M[G_0][K]$ の実物は $M[G_0]$ のもので、現在のサイズは $\aleph_1$ です。つまり、$2^{\aleph_0} = \aleph_1$。 $\bigcup K$ の行は $\omega_1$ の異なるサブセットであり、そのうちの $|\omega_5|$ があります。さて、$\omega_5$ は 3 番目の不可算枢機卿なので、$2^{\aleph_1} \ge \aleph_3$ になります。

上限については、$M[G_0]$ で計算します。ハウスドルフの公式 (@thm:cof-hausdorff) は次のようになります。
$$ \aleph_5^{\aleph_0} = \aleph_5 \cdot \aleph_4 \cdot \aleph_3^{\aleph_0} = \aleph_5, \qquad \aleph_5^{\aleph_3} = \aleph_5 \cdot \aleph_4 \cdot \aleph_3^{\aleph_3} = \aleph_5 \cdot 2^{\aleph_3} = \aleph_5 , $$
$\aleph_3^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = \aleph_3$以来。つまり、$|\mathbb{Q}| \le \aleph_5$。 $M[G_0]$ の基本 $\omega_3$ とともに @prop:pcar-power-bound を使用します。拡張子 $\mathcal{P}(\omega_3)$ には、最大でも $|\omega_5|$ 要素があります。 $\omega_3$ のサイズは $\aleph_1$ と $|\omega_5| = \aleph_3$ です。ということで$2^{\aleph_1} \le \aleph_3$。

*パート 2.* @thm:east-one と $\kappa = \aleph_1$ および $\lambda = \aleph_5$ により、モデル $M[H]$ は $M$ の基数と共ファイナリティを持ちます。その中の CH は true で、$1 \le n \le 4$ の場合は $2^{\aleph_n} = \aleph_5$ です。集合 $\operatorname{Fn}(\omega_3 \times \omega, 2)$ は、その要素が有限であるため、$M$ と $M[H]$ で同じです。 ZFCの各モデルと同様に$M[H]$にcccが付いています。したがって、2 番目のステップでは基数と共同ファイナリティも保存されます。 $\aleph_3$ には異なる実数が与えられるため、$2^{\aleph_0} \ge \aleph_3$ になります。

素敵な名前をもう一度数えてみます。現在は $M[H]$ です。ハウスドルフの公式による
$$ \aleph_3^{\aleph_0} = \aleph_3 \cdot \aleph_2 \cdot \aleph_1^{\aleph_0} = \aleph_3 \cdot 2^{\aleph_0} = \aleph_3, \qquad \aleph_3^{\aleph_n} \le (2^{\aleph_n})^{\aleph_n} = \aleph_5 \text{ for } 1 \le n \le 4 . $$
@prop:pcar-power-bound により、モデル $M[H][G]$ は $1 \le n \le 4$ の $2^{\aleph_0} \le \aleph_3$ および $2^{\aleph_n} \le \aleph_5$ を満たします。反対方向では、$M[H]$ の $\omega_1$ の $\aleph_5$ サブセットがまだ存在するため、$2^{\aleph_1} \ge \aleph_5$ になります。順序の法則により、$n = 2, 3, 4$ の値が得られます。 @fig:east-order は 2 つのオーダーを比較します。
:::

::: figure fig:east-order {fig=f9-east-order width=0.95}
二つの命令です。左: 実数が最初に来て、次に新しいモデルのポセットによって $\aleph_2$ と $\aleph_3$ が削除されます。 $M$ の枢機卿 $\aleph_4$ および $\aleph_5$ には新しい番号が付けられます。右: $\omega_1$ のサブセットが最初に来て、すべての枢機卿が生き残ります。
:::

::: example ex:east-powers (優れたモデルのその他の機能)
$N = M[H][G]$ には、$2^{\aleph_0} = \aleph_3$ と $2^{\aleph_1} = \aleph_5$ があります。これら 2 つの値は、他の多くの権限をすでに修正しています。 $N$で計算します。

- $\aleph_2^{\aleph_0} = \aleph_3$。 2 つの境界は $2^{\aleph_0} \le \aleph_2^{\aleph_0} \le \aleph_3^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = 2^{\aleph_0}$ です。
- $\aleph_4^{\aleph_1} = \aleph_5$。同じく$2^{\aleph_1} \le \aleph_4^{\aleph_1} \le (2^{\aleph_1})^{\aleph_1} = 2^{\aleph_1}$。
- $\aleph_4^{\aleph_0} = \aleph_4$。ここでは、$\aleph_4 > 2^{\aleph_0}$、および最初の項目の境界は適用されません。ハウスドルフの公式では $\aleph_4^{\aleph_0} = \aleph_4 \cdot \aleph_3^{\aleph_0} = \aleph_4 \cdot \aleph_3$ が得られます。
:::

## 旧モデルのポーズセット

$\mathbb{P}_0$ は両方のモデルで同じセットであるため、正しい順序で両方のポーズセットは $M$ から取得されます。したがって、@thm:pcar-product が適用されます。フィルタ $G \times H$ は、$M$ ではなく $\mathbb{P}_0 \times \mathbb{P}_1$ では汎用です。
$$ M[H][G] = M[G \times H] = M[G][H] . $$
したがって、最初に $\mathbb{P}_0$ を使用して、次に $\mathbb{P}_1$ を使用して強制法することもできます。これにより、適切なモデルが得られます。したがって、ステップの順序自体は問題ありません。パート 1 の害は、2 番目のポーズの選択から生じました。ポセット $\mathbb{Q}$ には、$M[G_0]$ の新しい実数を持つ条件が含まれており、$\mathbb{P}_1$ には、$M$ の実数を持つ条件のみが含まれます。

しかし、現在、$\mathbb{P}_1$ はモデル $M[G]$ の奇妙なポーズセットになっています。 $M$ では、$\omega_1$-closed です。 $M[G]$ ではそうではありません。 $c \in 2^\omega$ を $M$ にない $M[G]$ の実数とし、$p_n$ を $k < n$ に対する $p_n(0, k) = c(k)$ の条件とします。各 $p_n$ は有限関数であるため、$\mathbb{P}_1$ 内にあります。シーケンス $(p_n)_{n \in \omega}$ は減少しています。下限 $q \in \mathbb{P}_1$ は $M$ の関数となり、$c \in M$ が得られます。したがって、下限はありません。

@thm:pcar-closed は、$\mathbb{P}_1$ が $M$ に実数を加算しないことを示します。 $M[G]$ に実数を追加しますか? @thm:pcar-closed を $M[G]$ に使用することはできません。命題のパート 2 は、$M[G \times H]$ で最大 $\aleph_3$ 実数を数えますが、これも答えではありません。新しい実数は依然としてその 1 つである可能性があります。答えはノーであり、これら 2 つのポーズとは何の関係もない理由でそれが成り立ちます。

::: check chk:east-two
1. 悪い順序で、2 番目のポーズセットを $M[G_0]$ の $\operatorname{Fn}(\omega_5 \times \omega_2, 2, \omega_2)$ とします。どの枢機卿が失われますか？
2. パート 1 の不良モデルで $2^{\aleph_2}$ を見つけます。ここで、$\aleph_2$ は基数 $\omega_4^M$ です。
3. $2^{\aleph_0} = \aleph_2$、$2^{\aleph_1} = \aleph_4$、$2^{\aleph_2} = \aleph_4$が欲しいです。どの手順がどの順序で必要ですか?
4. $N$ で $\aleph_7^{\aleph_1}$ を計算します。
:::
