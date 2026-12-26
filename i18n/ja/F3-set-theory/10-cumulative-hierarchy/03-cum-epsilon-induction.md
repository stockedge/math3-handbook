---
title: ∈帰納法と∈再帰法
---

$\omega$ の帰納法は、より小さい数の場合から各自然数のステートメントを証明します。 Foundation は、$<$ の代わりに $\in$ を使用して、すべてのセットに同じ原則を与えます。

::: theorem thm:cum-epsilon-induction (∈誘導)
$\varphi(x)$ を、場合によってはパラメーターを含む式とします。各セット $x$ について、$\varphi(y)$ が各 $y \in x$ に対して成立する場合、$\varphi(x)$ が成立するとします。この場合、$\varphi(x)$ は各セット $x$ に対して成立します。
:::

::: proof
一部の $x$ に対して $\varphi(x)$ が失敗したとします。 $\varphi$ が失敗したセットの中で、@thm:cum-foundation-hierarchy と順順序数の順序に従って最低ランクの 1 つを選択します。 $x$と呼んでください。各 $y \in x$ のランクは @prop:cum-rank-properties だけ小さいため、$\varphi(y)$ が成立します。仮説により、$\varphi(x)$ が成り立ちますが、これは矛盾です。
:::

::: lean thm:cum-epsilon-induction
:::

原理は**∈誘導**です。ランクの代わりに推移閉包を使用して証明することもできます。$\varphi$ が失敗する $\operatorname{TC}(\{x\})$ のメンバーのセットに基礎を適用します。初めての利用はこちらです。

::: example ex:cum-no-cycles (メンバーシップサイクルなし)
$x$ には $x \in x$ が設定されていません。 $\varphi(x)$ を $x \notin x$ と言わせます。各 $y \in x$ に対して $\varphi(y)$ が成り立つとします。 $x \in x$ の場合、$y = x$ は $y \in y$ を持つ $x$ のメンバーであり、$\varphi(y)$ と矛盾します。したがって、$\varphi(x)$ が成立し、@thm:cum-epsilon-induction によるすべてのセットに対して $\varphi$ が成立します。 「$x \in y \in x$ には $y$ はない」という $\varphi(x)$ との同じ議論は、長さ 2 のサイクルを除外します。@thm:zfc-no-self-member は、最初の事実を基礎から直接証明しました。
:::

第 4 章と同様に、再帰は帰納法に従います。クラス $V$ 上の関係 $\in$ は十分に根拠があり (@prop:tfr-epsilon-well-founded)、集合のメンバーは集合を形成します。したがって、@thm:tfr-recursion-wf がそれに当てはまります。

*∈-recursion.* $G$ を $V$ のクラス関数とします。次に、$V$ にはクラス関数 $F$ が 1 つだけあります。
$$
F(x) = G(F \restriction x) \quad \text{各セットについて } x 、
$$ {#eq:cum-epsilon-recursion}
ここで$F \restriction x = \{(y, F(y)) : y \in x\}$。存在と一意性は両方とも関係 $\in$ の @thm:tfr-recursion-wf から得られ、一意性も $\in$ 帰納から得られます。

ランクはそのような再帰です。 @prop:cum-rank-properties、パート 3 までに、ランクは $G(f) = \sup\{f(y) + 1 : y \in \operatorname{dom} f\}$ で @eq:cum-epsilon-recursion を満たします。他の本ではこれをランクの定義とし、@prop:cum-rank-properties のパート 1 が定理になります。推移閉包も再帰です。
$$
\operatorname{TC}(x) = x \cup \bigcup \{\operatorname{TC}(y) : y \in x\} 。
$$ {#eq:cum-tc-recursion}
両側は $x$ を含む推移集合であり、それぞれが $x$ を含む各推移集合に含まれます。したがって、それらは等しいため、セクション 10.2 のテストでは、$16384$ より下のコードで @eq:cum-tc-recursion をチェックします。 @thm:tfr-mostowski、$\pi(x) = \{\pi(y) : y \mathrel{R} x\}$ のモストウスキー崩壊は、十分に根拠のある関係 $R$ に対する同種の再帰です。

::: check chk:cum-epsilon-induction
1. $\varphi(x)$ が、$x$ がある段階 $V_\alpha$ にあるとします。 $\varphi$ が基礎を使用せずに @thm:cum-epsilon-induction の仮説を満たすことを示します。ステップではどの公理が使用されますか?
2. $\in$ 再帰により、$x = \emptyset$ の場合は $F(x) = 0$、それ以外の場合は $F(x) = \sup\{F(y) : y \in x\} + 1$ を持つ関数 $F$ を定義します。順位は$F$でしょうか？
:::
