---
title: 3 つの場合の再帰
---

超有限再帰によるほとんどの定義は、各ステップで $F \restriction \alpha$ 全体を使用しません。 $F(0)$ を与え、$F(\alpha)$ から $F(\alpha + 1)$ を与え、以前のすべての値から $\lambda$ を上限として $F(\lambda)$ を与え、多くの場合それらの上限として与えられます。このセクションでは、そのような定義が @thm:tfr-recursion の場合であることを示します。

## 3つのケース

::: proposition prop:tfr-three-cases (3 つの場合の再帰)
$a$ をセットとし、$G_1$ と $G_2$ をすべてのセットのクラス関数とします。順序数には次のようなクラス関数 $F$ が 1 つだけあります。
1. $F(0) = a$;
2. 各順序数 $\alpha$ の $F(\alpha + 1) = G_1(F(\alpha))$。
3. 各限界順序数 $\lambda$ の $F(\lambda) = G_2(F \restriction \lambda)$。
:::

::: proof
集合 $g$ のケース別にクラス関数 $G$ を定義します。
$$ G(g) = \begin{cases} a & \text{if } g = \emptyset , \\ G_1(g(\beta)) & \text{if } g \text{ is a function with domain } \beta + 1 , \\ G_2(g) & \text{if } g \text{ is a function with domain a limit ordinal} , \\ \emptyset & \text{otherwise} . \end{cases} $$
@prop:wo-three-kinds ではケースが重複しないため、集合論の公式では $G$ が定義されます。 $F$ を $G$ に対する @thm:tfr-recursion の関数とします。次に、$F \restriction 0 = \emptyset$、つまり $F(0) = a$ です。関数 $F \restriction (\alpha + 1)$ にはドメイン $\alpha + 1$ があるため、$F(\alpha + 1) = G_1(F(\alpha))$ になります。リミット$\lambda$、$F(\lambda) = G_2(F \restriction \lambda)$の場合。 @prop:tfr-induction-three からは、@prop:tfr-recursion-unique のように一意性が続きます。
:::

::: lean prop:tfr-three-cases
:::

@fig:tfr-three-cases は、値が順序数である関数の最も一般的な制限ルール $G_2(g) = \sup \operatorname{ran} g$ を示します。次に、$F(\lambda) = \sup_{\beta < \lambda} F(\beta)$、以前のすべての値以上の最小順序。

::: figure fig:tfr-three-cases {fig=f3-tfr-three-cases width=0.7}
関数 $F$ は、$\omega + 2$ までの順序数にわたって 3 つのケースで定義されています。 $F(0), F(1), F(2), \dots$の値が上昇します。制限値 $\omega$ では、値は色の最高値となり、以前のすべての値が一度に使用されます。制限を超えると、各値は再びその前の値から取得されます。
:::

## 例

::: example ex:tfr-iterates (関数の反復)
$f$ を順序数から順序数へのクラス関数とし、$\alpha_0$ を順序数とします。 @prop:tfr-three-cases によって、次の $F$ が 1 つだけ存在します。
$$ F(0) = \alpha_0 , \qquad F(\beta + 1) = f(F(\beta)) , \qquad F(\lambda) = \sup_{\beta < \lambda} F(\beta) . $$
自然数 $n$、$F(n) = f^n(\alpha_0)$ の場合、$f$ を $\alpha_0$ $n$ 回適用した結果。値 $F(\omega)$ は、それらすべての最高値です。反復は、$\omega$: $F(\omega + 1) = f(F(\omega))$ 以降も続きます。セクション 4.5 では、最初の $\omega$ ステップを使用します。
:::

::: example ex:tfr-ordinal-sum (序数の合計)
順序数 $\alpha$ を修正します。範囲の上限が $a = \alpha$、$G_1(\gamma) = \gamma + 1$、$G_2$ の場合、@prop:tfr-three-cases は関数 $\beta \mapsto \alpha + \beta$ を与えます。
$$ \alpha + 0 = \alpha , \qquad \alpha + (\beta + 1) = (\alpha + \beta) + 1 , \qquad \alpha + \lambda = \sup_{\beta < \lambda} (\alpha + \beta) . $$
2 番目のルールは、$\alpha + 1 = (\alpha + 0) + 1$ 以降の $\beta = 0$ の @def:wo-successor の後継に一致します。ここに2つの合計があります。まず、帰納法により、自然な $n$ ごとに $1 + n = n + 1$、つまり $1 + \omega = \sup_{n < \omega} (n + 1) = \omega$ になります。次に、$\omega + 1$ は $\omega$ の後継であるため、$\omega + 1 > \omega$ になります。したがって、$1 + \omega \ne \omega + 1$ となり、順序数の合計は可換ではありません。第 5 章では、この合計を研究し、これが次々に発注されるウェルオーダーの注文タイプであることを証明します。
:::

::: example ex:tfr-stages (宇宙の段階)
$a = \emptyset$、$G_1(x) = \mathcal{P}(x)$、および $G_2(g) = \bigcup \operatorname{ran} g$ を使用すると、命題により集合が得られます。
$$ V_0 = \emptyset , \qquad V_{\alpha + 1} = \mathcal{P}(V_\alpha) , \qquad V_\lambda = \bigcup_{\beta < \lambda} V_\beta . $$
自然な $n$ の場合、$V_n$ は @sec:zfc-hereditarily-finite の集合 $H_n$ であり、$V_\omega$ は遺伝的に有限な集合の集合 $\mathrm{HF}$ です。第 10 章では、各セットが何らかの $V_\alpha$ にあることを証明します。
:::

::: pitfall
制限ルールを指定する必要があります。 $F(0) = 0$ および $F(\alpha + 1) = F(\alpha) + 1$ ルールは、$\omega$ に到達するルールがないため、$\omega$ でのみ $F$ を定義します。制限ルールの 2 つの選択肢により、2 つの異なる関数が得られます。各制限の $F(\lambda) = 0$、$F(\omega) = 0$ および $F(\omega + 1) = 1$。
:::

::: check chk:tfr-three-cases
1. $F(0) = 0$、$F(\alpha + 1) = F(\alpha) + 1$、$F(\lambda) = \sup_{\beta < \lambda} F(\beta)$とします。それぞれの $\alpha$ について $F(\alpha) = \alpha$ であることを証明します。
2. $2 + \omega$ と $\omega + 2$ を @ex:tfr-ordinal-sum のルールで計算します。彼らは平等ですか？
3. @prop:tfr-three-cases の証明で、ドメイン $1$ と値 $5$ を持つ関数、$g = \{(0, 5)\}$ の $G(g)$ は何ですか?
:::
