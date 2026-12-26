---
title: 汎用数量指定子の規則
---

F1 では、「すべての $x$、$P(x)$ に対して」ステートメントをオブジェクトに適用して使用します。すべての数値がプロパティを持つ場合、$7$ はそれを持ちます。このようなステートメントは、任意の $x$ をとり、それに対する $P(x)$ を証明することで証明します。このセクションでは、2 つの動きをルールに変換します。ルールの式は第5章と同様に一次言語$\mathcal{L}$の式であり、第3章のルールはそのままである。

::: definition def:fnd-forall-rules (汎用数量指定子の規則)
$\varphi$ を式、$x$ を変数、$t$ を項とします。

1. ルール ${\forall}\mathrm{E}$ は、$\varphi$ の $x$ の代わりに使用できる各用語 $t$ について、$\forall x \, \varphi$ から $\varphi[t/x]$ を推論します。
2. ルール ${\forall}\mathrm{I}$ は、前提 $\varphi$ の導出に関するオープンな仮定において $x$ が自由でない場合、$\varphi$ から $\forall x \, \varphi$ を推論します。

$$ \dfrac{\forall x \, \varphi}{\varphi[t/x]}\ {\forall}\mathrm{E} \qquad \dfrac{\varphi}{\forall x \, \varphi}\ {\forall}\mathrm{I} $$
どちらのルールも仮定を無視するものではありません。
:::

::: lean def:fnd-forall-rules
:::

ルール ${\forall}\mathrm{E}$ は、ルールとして読み取られる @cor:fol-instance の最初の部分です。その条件が必要なのです。言語 $\{<\}$ では、$y$ という用語は $\exists y \, (x < y)$ の $x$ に置き換えることができず、不注意に置き換えた式 $(\exists y \, (x < y))[y/x]$ は $\exists y \, (y < y)$ になります。自然数に関する真の文 $\forall x \, \exists y \, (x < y)$ から、偽の $\exists y \, (y < y)$ を推測します。このような用語で ${\forall}\mathrm{E}$ を使用するには、まずバインドされた変数の名前を変更します。$\forall x \, \exists z \, (x < z)$ は $\forall x \, \exists y \, (x < y)$ (@prop:fnd-renaming) から派生可能であり、$y$ はその中の $x$ の代わりに使用できます。

ルール ${\forall}\mathrm{I}$ には、新しい種類の条件、つまりステップ上の導出全体に関する条件が必要です。

::: definition def:fnd-eigenvariable (固有変数条件)
$\varphi$ から $\forall x \, \varphi$ への ${\forall}\mathrm{I}$ のステップでは、変数 $x$ がステップの *固有変数* です。このステップの **固有変数条件** は、$\varphi$ の導出に関する任意の公開仮定において $x$ が自由ではないことを示しています。 @sec:fnd-exists のルール ${\exists}\mathrm{E}$ には、固有変数条件とも呼ばれる、同じ種類の条件があります。
:::

::: lean def:fnd-eigenvariable
:::

条件は「任意」の正式な形です。 $x$ が自由であるオープン仮定は、$x$ について何かを示すため、仮定が有効である間、$x$ は任意ではありません。この条件は、前提の導出においてオープンな仮定のみを調べます。ステップ放電より上のルールはカウントされないという仮定と、ステップより下のルールがカウントされるという仮定はカウントされます。

::: example ex:fnd-forall-and (数量詞の下の接続詞)
@fig:fnd-opening は $\vdash \forall x \, (P(x) \wedge Q(x)) \to \forall x \, P(x)$ を派生します。ステップ ${\forall}\mathrm{E}$ では、$x$ という用語自体が $\varphi[x/x] = \varphi$ とともに使用されます。ステップ ${\forall}\mathrm{I}$ では、唯一の開いた仮定は $\forall x \, (P(x) \wedge Q(x))$ であり、$x$ はその中にバインドされています。したがって、条件は当てはまりますが、以下のルール ${\to}\mathrm{I}^1$ は後でこの仮定を解消します。
:::

::: example ex:fnd-swap (2 つの汎用数量指定子が交換可能)
$\forall x \, \forall y \, R(x, y) \vdash \forall y \, \forall x \, R(x, y)$:
$$ \dfrac{\dfrac{\dfrac{\dfrac{\forall x \, \forall y \, R(x, y)}{\forall y \, R(x, y)}\ {\forall}\mathrm{E}}{R(x, y)}\ {\forall}\mathrm{E}}{\forall x \, R(x, y)}\ {\forall}\mathrm{I}}{\forall y \, \forall x \, R(x, y)}\ {\forall}\mathrm{I} $$
${\forall}\mathrm{E}$ の 2 つのステップでは、$x$ および $y$ という用語が使用されます。開いた仮定は文であるため、${\forall}\mathrm{I}$ の両方のステップは条件を満たします。
:::

## 間違った導出

@fig:fnd-faulty-forall は、条件なしで何が問題になるかを示します。 ${\forall}\mathrm{I}$ の最初のステップでは、$P(x)$ から $\forall x \, P(x)$ が結論付けられますが、$P(x)$ は未解決の仮定です。これは「$x$が$P$というプロパティを持つとする。$x$は任意なので各要素は$P$を持つ」という議論です。ツリーの残りの部分は正しく、$\forall x \, (P(x) \to \forall x \, P(x))$ という文で終わります。この文は、ユニバース $\{0, 1\}$ および $P = \{0\}$ の構造では false です。$x = 0$ の場合、$P(0)$ の部分は true で、$\forall x \, P(x)$ は false です。

::: figure fig:fnd-faulty-forall {fig=f2-fnd-faulty-forall width=0.95}
左: 固有変数条件を破る木。色のステップ ${\forall}\mathrm{I}$ では、仮定 $P(x)$ がオープンであり、その中で $x$ がフリーです。 ${\forall}\mathrm{I}$ の 2 番目のステップ (一番下) は、オープンな仮定がないため、正しいです。右: 結論が偽である 2 つの要素を含む構造。塗りつぶされた要素は $P$ にあります。
:::

したがって、条件のない微積分は、何らかの構造によって偽となる文を導き出すことになります。 @sec:fnd-soundness の健全性定理は、条件付きの計算ではそのような文が導出されないことを示しています。導出における自由変数は、証明における名前と同様、1 つの固定された未知の要素を表します。それについて語る未解決の仮定がない場合にのみ、その主張がすべての要素に当てはまると結論付けることができます。

${\forall}\mathrm{I}$ のステップは、前提内で自由ではない変数を定量化することもできます。ルールは $P(c)$ から $\forall x \, P(c)$ を与えます。これは各構造の $P(c)$ と同じです。この条件は、オープン仮定で $x$ が自由でない限り成立し、ここで $x$ はどの式にも出現しない可能性があります。

::: check chk:fnd-forall
1. $\vdash \forall x \, P(x) \to P(f(c))$ を導出し、${\forall}\mathrm{E}$ がどの用語を使用するかを言います。
2. このツリーはどのような仮定から派生したものですか? $\dfrac{\dfrac{\forall x \, R(x, x)}{R(y, y)}\ {\forall}\mathrm{E}}{\forall y \, R(y, y)}\ {\forall}\mathrm{I}$
3. ${\forall}\mathrm{E}$ が $\forall x \, \exists y \, R(x, y)$ から $\exists y \, R(y, y)$ を与えないのはなぜですか?
:::
