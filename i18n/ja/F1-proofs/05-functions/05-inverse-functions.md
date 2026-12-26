---
title: 逆関数
---

関数 $f(x) = 3x + 2$ は 3 を乗算してから 2 を加算します。元に戻すには、2 を引いてから 3 で除算します。これを行う関数 $g(y) = \tfrac{y - 2}{3}$ は、$f$ の逆です。このセクションでは、どの機能を元に戻すことができるかを尋ねます。答えは、まさに全単射です。

## 関数の逆関数

::: definition def:inverse-function (逆関数)
$f \colon A \to B$ にしましょう。関数 $g \colon B \to A$ は、次の場合に $f$ の **逆関数** です。
$$ g \circ f = \operatorname{id}_A \qquad\text{and}\qquad f \circ g = \operatorname{id}_B , $$
つまり、$a \in A$ ごとに $g(f(a)) = a$、$b \in B$ ごとに $f(g(b)) = b$ になります。逆関数を持つ関数は可逆関数と呼ばれます。
:::

両方の方程式が必要です。 1 つ目は、$g$ が $f$ を元に戻すことを示しています。 2 つ目は、$f$ が $g$ を元に戻すことを示しています。 $f(x) = 3x + 2$ と $g(y) = \tfrac{y - 2}{3}$ については、両方をチェックします。
$$ g(f(x)) = \frac{(3x + 2) - 2}{3} = x, \qquad f(g(y)) = 3 \cdot \frac{y - 2}{3} + 2 = y . $$

関数には最大でも 1 つの逆関数があります。 $g$ と $h$ が $f$ の逆であるとします。次に、@prop:fun-comp-assoc を使用すると、
$$ g = g \circ \operatorname{id}_B = g \circ (f \circ h) = (g \circ f) \circ h = \operatorname{id}_A \circ h = h . $$
したがって、その逆について話すことができ、それを $f^{-1}$ と書きます。関数 $f$ と $f^{-1}$ は相互に元に戻すので、$f$ は $f^{-1}$ および $(f^{-1})^{-1} = f$ の逆になります。

## 逆数と全単射

::: theorem thm:bijective-iff-inverse (関数は全単射の場合にまさに可逆です)
関数 $f \colon A \to B$ は、$f$ が全単射である場合に限り、逆関数を持ちます。
:::

::: proof
まず、$f$ に逆の $g$ があるとします。 $f$ が単射であることを示すには、$f(a) = f(a')$ とします。 $g$ を両側に適用します: $g(f(a)) = g(f(a'))$、つまり $a = a'$。 $f$ が全射であることを示すには、$b \in B$ とします。すると、$a = g(b)$ は $f(a) = f(g(b)) = b$ を持つ $A$ の要素になります。したがって、$f$ は全単射です。

ここで、$f$ が全単射であると仮定します。 $b \in B$にしましょう。 $f$ は全射法なので、$f(a) = b$ を伴う $a \in A$ が存在します。 $f$ は単射であるため、そのような $a$ は 1 つだけあります: $f(a) = b = f(a')$ の場合は、$a = a'$。したがって、$b$ を $f(a) = b$ を持つ 1 つの要素 $a \in A$ に送信するルールは、各 $b \in B$ に $A$ の 1 つの要素を正確に割り当てます。関数 $g \colon B \to A$ を定義します。その定義により、各 $b \in B$ に対する $f(g(b)) = b$。各 $a \in A$ について、要素 $g(f(a))$ は、$f$ が $f(a)$ にマップされる 1 つの要素です。 $a$自体がそういう要素なので、$g(f(a)) = a$。したがって、$g$ は $f$ の逆になります。
:::

::: lean thm:bijective-iff-inverse
:::

この証明では、逆行列を見つける方法も説明します。つまり、$f(a) = b$ を $a$ に対して解くというものです。方程式に $b$ ごとに 1 つの解しかない場合、その解は $f^{-1}(b)$ になります。 @def:preimageの表記について説明します。 $f$ が全単射の場合、プリイメージ $f^{-1}(\{b\})$ は 1 つの要素を持つ集合 $\{f^{-1}(b)\}$ になります。したがって、$f^{-1}$ の 2 つの意味は一致します。

::: example ex:fun-inverse-root (平方根の逆数)
関数 $h \colon [0, \infty) \to [0, \infty)$、$h(x) = x^2$ は、@pit:fun-domain-codomain-matter によって全単射です。その逆は $h^{-1}(y) = \sqrt{y}$ です。確かに、$x \geq 0$ の場合は $\sqrt{x^2} = x$、$y \geq 0$ の場合は $(\sqrt{y})^2 = y$ です。 $\mathbb{R}$ のすべてで、最初の方程式 $\sqrt{(-3)^2} = 3$ は失敗します。
:::

$f \colon \mathbb{R} \to \mathbb{R}$ またはその一部に逆関数がある場合、$f^{-1}$ のグラフは、$y = x$ の線に反映された $f$ のグラフになります。点 $(a, b)$ は、$b = f(a)$ のとき、つまり $a = f^{-1}(b)$ のとき、つまり $(b, a)$ が $f^{-1}$ のグラフ上にあるとき、$f$ のグラフ上にあります。 $y = x$ でのリフレクションにより、2 つの座標が交換されます。 @fig:inverse-mirror は、平方と平方根についてこれを示します。

::: figure fig:inverse-mirror {fig=f1-inverse-mirror width=0.5}
$0 \leq x \leq 2$の$y = x^2$のグラフとその逆の$y = \sqrt{x}$のグラフ。最初のグラフの点 $(1.5, 2.25)$ と 2 番目のグラフの点 $(2.25, 1.5)$ は、破線 $y = x$ の鏡像になります。
:::

::: proposition prop:fun-inverse-composite (合成の逆)
$f \colon A \to B$ と $g \colon B \to C$ が全単射の場合は、$(g \circ f)^{-1} = f^{-1} \circ g^{-1}$ になります。
:::

::: proof
複合 $g \circ f$ は @cor:fun-comp-bijective によって全単射なので、逆関数があります。 $f^{-1} \circ g^{-1}$ が @def:inverse-function の両方の方程式を満たすことを確認します。連想性により、
$$ (f^{-1} \circ g^{-1}) \circ (g \circ f) = f^{-1} \circ (g^{-1} \circ g) \circ f = f^{-1} \circ \operatorname{id}_B \circ f = f^{-1} \circ f = \operatorname{id}_A , $$
同じように$(g \circ f) \circ (f^{-1} \circ g^{-1}) = \operatorname{id}_C$。逆数は一意なので、$f^{-1} \circ g^{-1}$となります。
:::

靴下を履いてから靴を履きます。これを元に戻すには、まず靴を脱いでから靴下を脱ぎます。命題のように順序が逆になります。

## 左右逆

全単射関数ではない関数には逆関数がありません。ただし、片側でそれを元に戻す機能を持たせることもできます。

::: definition def:left-inverse (左右逆)
$f \colon A \to B$ にしましょう。関数 $g \colon B \to A$ は、$g \circ f = \operatorname{id}_A$ の場合、$f$ の**左逆関数**です。関数 $h \colon B \to A$ は、$f \circ h = \operatorname{id}_B$ の場合、$f$ の**右逆関数**です。
:::

「左」という言葉は、$g \circ f$ の $g$ の場所を指します。逆関数は、左逆関数であると同時に右逆関数でもあります。

::: proposition prop:left-inverse-injective (片面反転)
$f \colon A \to B$ にしましょう。

1. $f$ に左逆行列がある場合、$f$ は単射です。
2. $f$ に右逆行列がある場合、$f$ は全射になります。
:::

::: proof
1. $g$ を左逆行列とし、$f(a) = f(a')$ とします。次に$a = g(f(a)) = g(f(a')) = a'$。
2. $h$ を右逆行列とし、$b \in B$ とします。この場合、$a = h(b)$ は $f(a) = f(h(b)) = b$ を満たします。
:::

これらは、@thm:bijective-iff-inverse の証明の最初の部分の 2 つの部分です。その逆も、条件が 1 つと新しいアイデアが 1 つあれば成立します。 @fig:left-right-inverse は両方を示します。

::: figure fig:left-right-inverse {fig=f1-left-right-inverse width=0.95}
(a) インジェクション $f$ (黒) と左インバース $g$ (カラー)。関数 $g$ は、$f(1) = a$ を 1 に、$f(2) = b$ を 2 に戻し、$f$ の値ではない要素 $c$ を 1 に送ります。 (b) 全射 $f$ (黒) と右反転 $h$ (色)。 $B$ の各要素について、関数 $h$ は、$f$ がそれにマップする要素 $h(b) = 3$ を 1 つ選択します。ただし、$h(b) = 2$ も機能します。
:::

$f \colon A \to B$ を単射とし、$A$ に少なくとも 1 つの要素 $a_0$ を持たせます。左逆 $g$ を構築します。 $f$ の範囲内の $b$ の場合、$f(a) = b$ を持つ $a$ が 1 つだけ存在し、$g(b) = a$ とします。範囲外の$b$の場合は$g(b) = a_0$とさせていただきます。次に、$a \in A$ ごとに $g(f(a)) = a$ になります。要素 $a_0$ は範囲外の要素に必要であり、条件 $A \neq \varnothing$ がそれを保証します。 ($\varnothing$ から $B$ への空の関数は単射的ですが、$B \neq \varnothing$ には $B$ から $\varnothing$ への関数は存在しません。)

$f \colon A \to B$ を全射的とします。右逆 $h$ の場合、各 $b \in B$ に対して、空ではない集合 $f^{-1}(\{b\})$ の 1 つの要素 $h(b)$ を選択する必要があります。 $B$ が有限の場合、一度に 1 つずつ選択します。 $B$ が無限の場合、一度に無限に多くの選択を行う必要がありますが、通常の集合の公理では、さらなる公理がなければこれが可能であることは証明されません。このさらなる公理が選択の公理です。空ではないセットの各族に対して、各セットから 1 つの要素を選択する関数があります。 @exr:fun-right-inverse-choice は、それを使って正しい逆関数を構築するように求めます。

::: check chk:fun-inverses
1. $f \colon \mathbb{R} \to \mathbb{R}$、$f(x) = 5 - 2x$ の逆数を求め、@def:inverse-function の両方の方程式を確認します。
2. $f \colon \{1, 2\} \to \{a, b, c\}$ を $f(1) = c$ および $f(2) = a$ とします。 $f$ の 2 つの異なる左逆行列を見つけます。 $f$ に右逆行列がないのはなぜですか?
3. $f \colon \mathbb{R} \to \mathbb{R}$ を全単射とします。 $(f^{-1} \circ f)(7)$とは何ですか? $f^{-1}(f^{-1}(f(f(7))))$とは何ですか?
:::
