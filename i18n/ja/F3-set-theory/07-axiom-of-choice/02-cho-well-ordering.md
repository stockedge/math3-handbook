---
title: 整序定理
---

第 6 章では、順序が整った集合の基数を定義しました。どのセットにありますか?どれも選択可能です。ゼルメロは 1904 年 [@zermelo1904] でこれを証明しました。彼のアイデアは、セットをリストすることです。最初の要素を選択し、残りから次の要素を選択し、何も残らなくなるまで順序数を調べ続けます。

::: theorem thm:cho-well-ordering (整序定理)
選択公理を仮定します。そして、各セットには順序があります。
:::

各集合が適切な順序を持っているというステートメントを、**適切な順序定理**と呼びます。

::: proof
$A$を集合とし、$f$を集合$\mathcal{P}(A) \setminus \{\emptyset\}$に対する選択関数とする。セット $A$ はそれ自体の要素ではないため、リストの終わりのマークとして使用できます。超有限再帰(@thm:tfr-recursion)により、順序数$\alpha$ごとに定義

$$
a_\alpha = \begin{cases} f(A \setminus \{a_\beta : \beta < \alpha\}) & \text{このセットが空でない場合} \\ A & \text{そうでない場合。} \end{cases}
$$

$\alpha < h(A)$ ごとに $a_\alpha \ne A$、@thm:crd-hartogs のハートグス数があるとします。したがって、$\alpha < h(A)$ を含む各 $a_\alpha$ は、$\beta < \alpha$ を含むすべての $a_\beta$ とは異なる $A$ の要素です。したがって、$\alpha \mapsto a_\alpha$ は、$h(A)$ を $A$ に注入したものです。これは @thm:crd-hartogs と矛盾します。したがって、$a_\theta = A$ には少なくとも $\theta$ が存在します。次に $A = \{a_\beta : \beta < \theta\}$、マップ $\beta \mapsto a_\beta$ は $\theta$ から $A$ への全単射です。 $a_\beta < a_\gamma$ の注文は、$\beta < \gamma$ が $A$ で正常な注文である場合にのみ、$\theta$ の注文のコピーであるためです。
:::

::: lean thm:cho-well-ordering
:::

@fig:cho-zermelo は、7 つの点のセットでの再帰を示します。選択関数は、再帰が開始される前に、すべての選択を一度に行います。これが証明のポイントです。再帰には各ステップにルールが必要であり、$f$ がそのルールです。

::: figure fig:cho-zermelo {fig=f3-cho-zermelo width=0.7}
7 点のセット $A$ に対する @thm:cho-well-ordering の再帰。ステップ $\alpha$ で、選択関数 $f$ は、まだリストされていないポイントから $a_\alpha$ を選択します。リスト $a_0, a_1, \dots, a_6$ は、タイプ $7$ の $A$ の順序が正しいものです。
:::

証明は単なる秩序以上のものをもたらします。順序数 $\theta$ は $A$ と同数であるため、各セットには @def:crd-cardinal の意味での基数 $|A|$ があります。第 6 章は、任意の順序で指定されたセットだけでなく、すべてのセットに適用されます。

::: corollary cor:cho-cardinal (各セットには枢機卿があります)
選択公理を仮定します。次に、各セット $A$ は一意の基数 $|A|$ と等価であり、$A$ が $B$ に注入される場合に限り、どのセットでも $A$ および $B$、$|A| \le |B|$ になります。
:::

::: proof
@thm:cho-well-ordering によって、$A$ は順序が整い、@prop:crd-compare が残りを与えます。
:::

::: lean cor:cho-cardinal
:::

誰も $\mathbb{R}$ の順序を書き留めることはできません。定理はそれが存在することを示していますが、その証明はそれを見つける方法を示していません。

::: check chk:cho-well-ordering
1. 選択関数 $f(X) = \max X$ を使用して、$A = \{1, 2, 3\}$ で証明の再帰を実行します。整った順序とは何ですか? $\theta$ とは何ですか?
2. 再帰で終了マークとして $\emptyset$ ではなく $A$ が使用されるのはなぜですか?
3. $\omega$ の空ではないサブセットに対する選択関数 $f(X) = \min X$ を使用すると、$A = \omega$ の $\theta$ は何になりますか?
:::
