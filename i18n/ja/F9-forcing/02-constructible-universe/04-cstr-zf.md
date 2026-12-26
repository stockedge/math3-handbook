---
title: Lさんはモデルです
---

$\mathbf{L}$ における累乗集合の公理は真ですか? $\omega$ の新しいサブセットが $L_{\omega + 1}$ に、別のサブセットが $L_{\omega + 2}$ に表示されますが、これがいつ終了するかはわかりません。しかし、それを知る必要はありません。 $\mathbf{L}$ にある $\omega$ のサブセットは、$\mathbf{V}$ のセットを形成します。それぞれに最初のステージがあり、置き換えることにより、これらのステージの最高値は $\gamma$ になります。したがって、$L_\gamma$ にはそれらがすべて含まれており、$L_\gamma$ は $\mathbf{L}$ の要素です。これは、このセクションのほとんどの証明のパターンです。必要なものすべてを含む 1 つのステージを見つけます。

分離の公理には 2 番目のアイデアが必要です。 $A \in \mathbf{L}$ とし、$\varphi(x)$ を式とします。 $\{x \in A : \varphi^{\mathbf{L}}(x)\}$は$\mathbf{L}$の中にありますか？ $\varphi^{\mathbf{L}}$ の量化子は $\mathbf{L}$ のすべてに対して実行され、新しいステージは前のステージで定義可能なサブセットのみを取得します。したがって、$\varphi$ が $\mathbf{L}$ と同じ真理値を持つステージ $L_\beta$ が必要です。

## Lのステージの反省

F3 は、$V_\alpha$ (@thm:cum-reflection) ステージでこれを証明します。この証明では、ステージが成長することと、限界ステージが以前のステージの結合であることのみを使用します。セクション 2.6 ではこのケースが必要なので、$L_\alpha$ に対しても、また $\mathbf{Ord}$ の代わりに通常の枢機卿に対しても繰り返します。クラス $\mathbf{Ord}$ 自体については、$L_{\mathbf{Ord}} = \mathbf{L}$ と書きます。

::: lemma lem:cstr-reflection (Lのステージの反省)
$\theta$ を $\mathbf{Ord}$ または通常の不可算基数とし、$\varphi_1, \dots, \varphi_k$ を数式とします。各 $\alpha < \theta$ には、$\alpha < \beta < \theta$ を伴う制限順序数 $\beta$ があり、各 $i$ およびすべての $\bar{a} \in L_\beta$ について、
$$ \varphi_i^{L_\beta}(\bar{a}) \iff \varphi_i^{L_\theta}(\bar{a}) . $$ {#eq:cstr-reflection}
:::

$\theta = \mathbf{Ord}$ の場合、これは ZF の定理のスキーマであり、公式のリストごとに 1 つあります。

::: proof
$\neg$、$\wedge$、$\exists$ のみを使用して数式を作成し、それらのすべての部分式をリストに追加します。リストの各式 $\exists y\, \psi(y, \bar{x})$ と各 $\bar{a} \in L_\theta$ について、$w_\psi(\bar{a})$ を最小の $\gamma < \theta$ とし、一部の $b \in L_\gamma$ が $\psi^{L_\theta}(b, \bar{a})$ を持つようにします。そのような $b$ がない場合は、$w_\psi(\bar{a}) = 0$ にします。

$\beta < \theta$ にしましょう。 $L_\beta$ の有限シーケンスのセットはセットであるため、値 $w_\psi(\bar{a})$ を $\bar{a} \in L_\beta$ に置き換えることにより、リストのすべての $\psi$ を引き継ぐ最高値 $h(\beta)$ が得られます。 $h(\beta) < \theta$が必要です。 $\theta = \mathbf{Ord}$ の場合、これは明らかです。基数 $\theta$ の場合、@prop:cstr-levels のパート 4 による $|L_\beta| < \theta$ があり、$L_\beta$ の有限シーケンスのセットのサイズも $\theta$ より小さくなります。 $\theta$はレギュラーなので最高値は$\theta$以下になります。

$\beta_0 = \alpha + 1$ とし、$\beta_{n+1}$ を $\beta_n + 1$ と $h(\beta_n)$ の大きい方とします。 $\beta = \sup_n \beta_n$にしましょう。 $\theta$ は正則で不可算であるか、$\mathbf{Ord}$ であるため、これは極限順順序数であり、$\beta < \theta$ です。構造上、$\bar{a} \in L_\beta$ と一部の $b \in L_\theta$ に $\psi^{L_\theta}(b, \bar{a})$ がある場合、一部の $b \in L_\beta$ にはそれがあります。実際、有限個の $\bar{a}$ は 1 つの $L_{\beta_n}$ 内にあり、その後 $b$ は $L_{\beta_{n+1}}$ 内に見つかります。

ここで、式の帰納法によって @eq:cstr-reflection を証明します。原子式の場合は明確で、$\neg$ と $\wedge$ を経由します。 $\exists y\, \psi$ と $\bar{a} \in L_\beta$ の場合: $L_\beta$ が true の場合、証人 $b \in L_\beta$ は $\psi^{L_\beta}(b, \bar{a})$ を持っているため、帰納法により $\psi^{L_\theta}(b, \bar{a})$ になります。 $L_\theta$ で true の場合、$L_\beta$ には証人が存在し、誘導を逆の方向に使用します。
:::

@fig:cstr-reflection は証明の手順を示します。

::: figure fig:cstr-reflection {fig=f9-cstr-reflection width=0.85}
式 $\exists y\, \psi(y, a)$ を反映したステージ $L_\beta$。 $\mathbf{L}$ に証人がいる $a \in L_{\beta_n}$ ごとに、$L_{\beta_{n+1}}$ に 1 つあります。これらのステージの和集合 $L_\beta$ には、要素ごとに 1 つずつ存在するウィットネスが含まれています。
:::

選択の余地はありませんでした。私たちは証人がいる最小順序を採用し、証人を 1 人も採用しませんでした。

## 公理

::: theorem thm:cstr-zf (LはZFのモデルです)
$\varphi$ を ZF の公理とする。次に、ZF は $\varphi^{\mathbf{L}}$ を証明します。
:::

これはスキーマであり、公理ごとに 1 つの定理があります。 $\mathbf{L}$ は推移的であり、すべての順序数を含むため、$\mathbf{L}$ は [[inner-model|inner model]] であると言われます。

::: proof
$\mathbf{L}$ は推移的で空ではないため、@prop:absm-axiom-tests は何を表示するかを示します。

*拡張性と基礎*は各推移的クラスに当てはまります。

*ペアリング* $a, b \in \mathbf{L}$にしてください。ステージが成長するにつれて、両方が 1 つの $L_\alpha$ になります。次に、@prop:cstr-def-basic のパート 3 による $\{a, b\} \in \operatorname{Def}(L_\alpha) = L_{\alpha + 1}$。

*組合。* $A \in L_\alpha$ にしましょう。 $L_\alpha$ は推移的であるため、$A$ の要素の要素は $L_\alpha$ にあります。それで
$$ \bigcup A = \{x \in L_\alpha : (L_\alpha, \in) \models \exists y\ (y \in A \wedge x \in y)\} \in L_{\alpha + 1} . $$

*無限大* $\omega \in L_{\omega + 1}$。

*分離* $A, \bar{p} \in \mathbf{L}$ とし、$\varphi(x, \bar{z})$ を式とします。 $\alpha$ を $A, \bar{p} \in L_\alpha$ と組み合わせます。 @lem:cstr-reflection には、$\varphi^{L_\beta}(x, \bar{p})$ と $\varphi^{\mathbf{L}}(x, \bar{p})$ がそれぞれの $x \in L_\beta$ と同等となる $\beta > \alpha$ があります。 $A \subseteq L_\beta$があります。だから@lem:absm-two-readingsにより
$$ \{x \in A : \varphi^{\mathbf{L}}(x, \bar{p})\} = \{x \in L_\beta : (L_\beta, \in) \models x \in A \wedge \varphi(x, \bar{p})\} \in L_{\beta + 1} . $$

*冪集合* $A \in \mathbf{L}$にしてください。 $\mathbf{V}$ には、セット $\mathcal{P}(A) \cap \mathbf{L}$ が存在します。その中の各 $x$ について、$s(x)$ を $x \in L_\gamma$ を持つ最小の $\gamma$ とします。 $\mathbf{V}$ を置き換えることにより、これらすべての $x$ に対して $s(x) \le \gamma$ を含む順序数 $\gamma$ が存在します。つまり、$\mathcal{P}(A) \cap \mathbf{L} \subseteq L_\gamma$、および$L_\gamma \in \mathbf{L}$です。

*置換。* $A, \bar{p} \in \mathbf{L}$ とし、各 $x \in A$ に対して、$\psi^{\mathbf{L}}(x, y, \bar{p})$ を持つ $y \in \mathbf{L}$ が 1 つだけ存在すると仮定します。 $\mathbf{V}$ を置き換えると、これらの $y$ がすべて $L_\gamma$ および $L_\gamma \in \mathbf{L}$ になるように、$\gamma$ が存在します。
:::

::: remark rem:cstr-power-set (べき乗集合公理が使用される場所)
$\mathbf{V}$ のべき乗集合公理は、$\mathbf{L}$ のべき乗集合公理という 1 つの公理にのみ使用されます。選択公理はどこにも使用されていません。したがって、べき乗集合公理のない ZF は、$\mathbf{L}$ がべき集合公理なしの ZF の公理を満たすことを証明します。
:::

::: example ex:cstr-separation (なぜ 1 段階では不十分なのか)
$\varphi(x)$ が「$x$ は自然数の集合であり、順序数 $\alpha$ には $x \in L_\alpha$ と $x \notin L_{\omega + 1}$ がある」と言わせてください。 $x = \mathrm{Tr}$ の場合、これは $\mathbf{L}$ にも当てはまります。これを確認するには、$\omega + 1$ より上の順序数と、そこに至るまでのステージのシーケンスが必要です。したがって、$\mathrm{Tr}$ を含む $L_{\omega + 2}$ などのステージでは、$\varphi(\mathrm{Tr})$ が true であることを確認できません。つまり、$\omega + 1$ より上の順序数がありません。補題のステージ $L_\beta$ は、式内の集合よりはるかに上位にあるため、質問に答えることができます。
:::

この証明では 2 つの異なるものが「反射」と呼ばれていますが、そのうちの 1 つは利用できません。補助定理は、式ごとに、この式を反映する段階を与えます。すべての式に同時に 1 つの段階を与えるわけではありません。このようなステージは ZF のモデルとなるため、一貫性があるとしても ZF はそのモデルが存在することを証明できません (@thm:inc-second)。

::: check chk:cstr-zf
1. $a, b \in L_\alpha$ にしましょう。順序ペア $(a, b)$ を含むステージを検索します。
2. 冪集合の場合、なぜ$\mathcal{P}(A) \cap \mathbf{L}$がセットなのでしょうか？ $\mathcal{P}(A)$と同等ですか?
3. @lem:cstr-reflection の証明で、なぜ 1 ステップではなく、無限に多くのステップ $\beta_0 < \beta_1 < \dots$ を実行するのでしょうか?
4. ZF のどの公理が $L_{\omega + \omega}$ に当てはまりますか?ペアリング、ユニオン、インフィニティ、冪集合を試してください。
:::
