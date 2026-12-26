---
title: 一度に枢機卿は一人ずつ
---

まず、1 人の通常の枢機卿 $\kappa$ から始めます。 @thm:pcar-add-subsets は、$\operatorname{Fn}(\lambda \times \kappa, 2, \kappa)$ が $2^\kappa = \lambda$ を作成し、すべての枢機卿を保持すると言います。他の枢機卿 $\mu$ の $2^\mu$ はどうなりますか? $\kappa$ 以下では何も変わりません。 $\kappa$ より上では、何かを変更する必要があります。 $2^{\aleph_1} = \aleph_5$ の場合、順序の法則により $2^{\aleph_2} \ge \aleph_5$ が与えられるため、GCH は $\aleph_2$ でも失敗します。

::: theorem thm:east-one (1 つの値)
$M$ で GCH を true とします。 $M$ では、$\kappa$ を無限の通常の基数とし、$\lambda > \kappa$ を $\operatorname{cf}(\lambda) > \kappa$ の基数とします。 $\mathbb{P} = \operatorname{Fn}(\lambda \times \kappa, 2, \kappa)^M$ とし、$G$ を $M$ ではなく $\mathbb{P}$ で汎用的にします。次に、$M$ と $M[G]$ は同じ基数と同じ共同ファイナリティを持ちます。無限基数 $\mu$ ごとに、$M[G]$ では次のことが当てはまります。

1. $\mu < \kappa$ の場合、$2^\mu = \mu^+$、および $\mu$ は $M$ と同じサブセットを持ちます。
2. $\kappa \le \mu < \lambda$ と $\operatorname{cf}(\lambda) > \mu$ の場合は、$2^\mu = \lambda$。特に$2^\kappa = \lambda$。
3. $\kappa \le \mu < \lambda$ と $\operatorname{cf}(\lambda) \le \mu$ の場合は、$2^\mu = \lambda^+$。
4. $\mu \ge \lambda$の場合は$2^\mu = \mu^+$。
:::

::: proof
$M$ には、GCH による $2^{<\kappa} = \kappa$ があります。したがって、@thm:pcar-add-subsets は、基数と共終点に関するクレーム、$\mu < \kappa$ のサブセットに関するクレーム、および $M[G]$ の $2^\kappa \ge \lambda$ を提供します。

*パート 1.* $\mu^+$ から $\mathcal{P}(\mu)$ への $M$ の全単射は、$\mathcal{P}(\mu)$ が同じセットであるため、依然として $M[G]$ の 1 つです。枢軸$\mu^+$も同様です。

*他の部分の上限。* $M$ で作業し、@prop:cof-gch-powers で計算します。 $\kappa < \operatorname{cf}(\lambda)$ なので、$\lambda^\kappa = \lambda$ になります。空ではない条件は、関数の範囲 $\kappa$ から $(\lambda \times \kappa) \times 2$、つまり $|\mathbb{P}| \le \lambda^\kappa = \lambda$ です。 @cor:pcar-fn により、ポセットは $(2^{<\kappa})^+$ チェーン条件を持ち、これは $\kappa^+$ チェーン条件になります。 $\mu \ge \kappa$にしましょう。次に、$\mathbb{P}$ にも $\mu^+$ チェーン条件があります。 @prop:pcar-power-bound により、$M[G]$ の $2^\mu$ は、最大でも $M$ の基数 $\lambda^\mu$ になります。この枢機卿は
$$ (\lambda^\mu)^M = \begin{cases} \lambda & \text{if } \mu < \operatorname{cf}(\lambda), \\ \lambda^+ & \text{if } \operatorname{cf}(\lambda) \le \mu < \lambda, \\ \mu^+ & \text{if } \lambda \le \mu . \end{cases} $$ {#eq:east-power}

*下限* 私たちは $M[G]$ で作業しています。 $\kappa \le \mu < \lambda$ の場合、順序の法則により $2^\mu \ge 2^\kappa \ge \lambda$ が得られます。パート 2 では、上限は $\lambda$ であり、同等です。パート 3 では、共終の法則により $\operatorname{cf}(\lambda) \le \mu < \operatorname{cf}(2^\mu)$ になります。したがって、$2^\mu \ne \lambda$、つまり $2^\mu \ge \lambda^+$ になります。これが上限です。パート 4 では、カントールの定理により $2^\mu \ge \mu^+$ が得られます。
:::

つまり、$\kappa$ 以降、$2^\kappa = \lambda$ であることがわかっている場合、$2^\mu$ は 2 つの法律で許可される最小の基数になります。これが可能な限り、値は $\lambda$ のままです。 $\lambda$ が単数の場合、$\mu$ が $\lambda$ の共ファイナリティに達すると、値は $\lambda^+$ にステップアップします。 $\lambda$ 以降、GCH は再び true になります。

$2^\kappa = \lambda$ の共終の法則はこの仮説であるため、仮説 $\operatorname{cf}(\lambda) > \kappa$ を弱めることはできません。

::: example ex:east-values (ℵ₁の力の3つの選択肢)
$\kappa = \aleph_1$ にしましょう。 $\lambda$ には 3 つの値を取ります。それぞれについて、定理により表内のべき乗が得られます。

| $\lambda$ | $2^{\aleph_0}$ | | | | $2^{\aleph_4}$ | $2^{\aleph_\omega}$ |
|---|---|---|---|---|---|---|
| $\aleph_4$ | $\aleph_1$ | | | | $\aleph_5$ | $\aleph_{\omega + 1}$ |
| $\aleph_{\omega + 1}$ | $\aleph_1$ | | | | $\aleph_{\omega + 1}$ | $\aleph_{\omega + 1}$ |
| $\aleph_{\omega_2}$ | $\aleph_1$ | | | | $\aleph_{\omega_2 + 1}$ | $\aleph_{\omega_2 + 1}$ |

*最初の行。* 枢機卿 $\lambda = \aleph_4$ はレギュラーです。したがって、$\mu = \aleph_1, \aleph_2, \aleph_3$ の場合は $2^\mu = \aleph_4$、$\aleph_4$ 以降は GCH が true になります。

*2行目* 枢機卿の$\aleph_{\omega + 1}$もレギュラーです。 $\aleph_1$ から $\aleph_\omega$ までのすべての $\mu$ はその下にあるため、すべて $\aleph_{\omega + 1}$ のパワーを持っています。

*3 行目。* ここでは $\operatorname{cf}(\lambda) = \aleph_2$。これは $\aleph_1$ より大きいため、$2^{\aleph_1} = \lambda$ が可能です。 $\mu = \aleph_2$ では、共終の法則により値 $\lambda$ が禁止され、パワーは $\lambda^+$ になります。 $\mu = \lambda$までそこに留まります。
:::

ここで、$M[G]$ を新しい地上モデルとして使用し、2 番目の基数で値を変更できますか? $\lambda > \kappa^+$ の場合、$M[G]$ では GCH が false になるため、@thm:east-one は再度適用されません。 @thm:pcar-add-subsets は 2 番目の基数で $2^{<\kappa} = \kappa$ のみを必要とします。次のセクションでは、これがすべてを決定することを示します。

::: check chk:east-one
1. $\kappa = \aleph_0$ と $\lambda = \aleph_{\omega_1}$ とします。 $M[G]$ で $2^{\aleph_0}$、$2^{\aleph_1}$、および $2^{\aleph_{\omega_1}}$ を検索します。
2. 証明では、$\mu > \kappa$ の $\mu^+$ 連鎖条件を使用します。なぜ$\mathbb{P}$がそれを持っているのですか？
3. 定理の仮説に反して、$\kappa = \aleph_1$ と $\lambda = \aleph_\omega$ としましょう。 $M[G]$ で $2^{\aleph_1} = \aleph_{\omega + 1}$ を表示します。
:::
