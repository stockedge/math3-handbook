---
title: フィルター、限外フィルター、ストーンの定理
---

無限ブール代数には原子がない可能性があるため、@thm:bool-finite-representation の証明は拡張されません。 M. H. ストーンは 1936 年に、各ブール代数が集合 [@stone1936] の代数と同型であることを証明しました。彼の証明は原子を最大の理想に置き換え、私たちは二重概念を使用します。有限代数のアトム $a$ は、その上の要素のセットによって決定され、これらのセットには各ブール代数で意味のある記述が含まれます。それらは限外フィルターです。

## フィルター

::: definition def:bool-filter (フィルター)
ブール代数 $B$ の **フィルター** は、$1 \in F$ のようなサブセット $F \subseteq B$ です。 $a, b \in F$の場合は$a \wedge b \in F$。 $a \in F$ と $a \leq b$ の場合は $b \in F$。フィルタは$0 \notin F$であれば適切です。
:::

::: lean def:bool-filter
:::

フィルターは「大きな」要素のセットであり、すべてが含まれていない場合に適切です。例:

1. 各 $a \in B$ について、セット $\{b : a \leq b\}$ はフィルターであり、$a$ の主要フィルターです。 $a \neq 0$の場合は適正です。
2. $\mathcal{P}(\mathbb{N})$ では、有限集合は主ではない適切なフィルターを形成します。
3. $\mathcal{L}_V$ では、式のセット $\Gamma$ に対して、クラス $[\varphi]$ と $\Gamma \models \varphi$ がフィルターを形成します。 @prop:plf-consequence-unsat で $\Gamma$ が満たされる場合はまさに適切です。

$0$、$\vee$、そして「以下」という二重概念が理想です。

$F$ がフィルターで、$b \in B$ の場合、セット $\{c : u \wedge b \leq c \text{ for some } u \in F\}$ がフィルターになります。これは、$F$ と $b$、$F$ と $b$ によって生成されたフィルターを含む最小のフィルターです。それぞれの $u \in F$ が $u \wedge b \neq 0$ のときが正確です。

## ウルトラフィルター

::: definition def:bool-ultrafilter (ウルトラフィルター)
$B$ の **ultrafilter** は、他の適切なフィルタには含まれない適切なフィルタ $U$ です。 $B$のウルトラフィルターのセットは$\operatorname{Ult}(B)$と書きます。
:::

::: lean def:bool-ultrafilter
:::

したがって、ウルトラフィルターは、$\subseteq$ で順序付けされた適切なフィルターのセットの最大の要素です。有限ブール代数では、限外フィルターは原子 (@fig:bool-ultrafilter) の主要なフィルターです。

::: figure fig:bool-ultrafilter {fig=f2-bool-ultrafilter width=0.55}
$a$ マークが付いているセットの限外フィルターを備えた立方体 $\mathcal{P}(\{a, b, c\})$。これは原子 $\{a\}$ の上の要素のセットであり、各ペア $A$ とその補数の 1 つだけが含まれています。
:::

::: proposition prop:bool-ultrafilter-char (ウルトラフィルター)
適切なフィルタ $U$ または $B$ の場合、これらは同等です。

1. $U$ は限外フィルターです。
2. $a \in B$、$a \in U$、または $a' \in U$ ごとに。
3. すべての $a, b \in B$、$a \vee b \in U$ の場合は $a \in U$ または $b \in U$。
:::

::: proof
1 と 2 が同等であることを証明します。 @exr:bool-ultrafilter-char は 3 を加算します。$U$ を限外フィルターとし、$a \notin U$ とします。 $U$ と $a$ で生成されるフィルターは $U$ より大きいため適切ではなく、一部の $u \in U$ では $u \wedge a = 0$ になります。次に、$u = u \wedge (a \vee a') = u \wedge a'$、つまり $u \leq a'$ と $a' \in U$ です。逆に、$U$ が 2 を満たすものとし、$G \supseteq U$ を $a \in G \setminus U$ を含むフィルタとします。そうすると、$a' \in U \subseteq G$なので、$0 = a \wedge a' \in G$、$G$は正しくありません。
:::

::: lean prop:bool-ultrafilter-char
:::

ウルトラフィルターは、2 番目の形式の $\mathbf{2}$ に対する準同型です。 $g \colon B \to \mathbf{2}$ が準同型の場合、$\{a : g(a) = 1\}$ は限外フィルターです。 $U$ がウルトラフィルターの場合、$a \in U$ および $g_U(a) = 0$ の関数 $g_U(a) = 1$ は準同型です。$U$ がフィルターであるため、$\wedge$ は維持され、@prop:bool-ultrafilter-char によって補完されます。 $\mathcal{L}_V$ の場合、これは限外フィルターが再び真理の割り当てであることを示します。$v$ は、$v$ が満たす式のクラスの限外フィルターを提供します。

## 限外フィルターの補題

::: lemma lem:bool-ultrafilter-exists (限外フィルター補題、可算場合)
$B$ を可算ブール代数とする。限外フィルターには$F$、$B$のそれぞれの適正フィルターが入っています。
:::

::: proof
$B$ の要素を $b_0, b_1, b_2, \dots$ としてリストします。 $F_0 = F$にしましょう。適切なフィルター $F_k$ が与えられた場合、適切な場合は $F_k$ および $b_k$ によって生成されるフィルターを $F_{k+1}$ とし、そうでない場合は $F_k$ および $b_k'$ によって生成されるフィルターとする。この場合、2 番目は適切です。$u \wedge b_k = 0$ と $w \wedge b_k' = 0$ と $u, w \in F_k$ の場合、$u \leq b_k'$ と $w \leq b_k$、つまり $u \wedge w \leq b_k' \wedge b_k = 0$ と $0 \in F_k$ になりますが、これは false です。

$U$ をチェーン $F_0 \subseteq F_1 \subseteq \dots$ の和集合とします。フィルターの各条件には、1 つの $F_k$ 内にある最大 2 つの要素が含まれるため、$U$ はフィルターであり、$0 \notin U$ です。各 $k$、$b_k$、または $b_k'$ は $F_{k+1} \subseteq U$ にあります。 @prop:bool-ultrafilter-char、$U$ は限外フィルターです。
:::

::: lean lem:bool-ultrafilter-exists
:::

証明では、リストの順序で要素ごとに 1 つの決定が行われます。 $\mathcal{P}(\mathbb{N})$ など、数えられない $B$ の場合、リストは存在しません。補題は依然として成り立ちますが、その証明には Zorn の補題が必要であり、この章のリンク セクションでそれが示されています。

## ストーンの表現定理

::: theorem thm:bool-stone (ストーンの表現定理)
$B$ をブール代数とし、それぞれの適切なフィルターが限外フィルター (たとえば、可算フィルター) 内に存在するようにします。 $X = \operatorname{Ult}(B)$ と $s(a) = \{U \in X : a \in U\}$ とします。この場合、$s$ は $B$ から $\mathcal{P}(X)$ への単射準同型です。したがって、$B$ は、$X$ のサブセットのブール代数 $s(B)$ と同型です。
:::

::: proof
ウルトラフィルターの場合、$U$、$a \wedge b \in U$ は、$a \in U$ および $b \in U$ のとき、$U$ はフィルターなので、$s(a \wedge b) = s(a) \cap s(b)$ になります。 @prop:bool-ultrafilter-char により、$a$ と $a'$ の正確に 1 つが $U$ に存在するため、$s(a') = X \setminus s(a)$ になります。したがって、$s$ は準同型です。

$a \neq b$ にしましょう。次に、$a \not\leq b$ または $b \not\leq a$。 $a \not\leq b$と言います。それ以外の場合は $a = a \wedge (b \vee b') = a \wedge b$ となるため、$a \wedge b' \neq 0$ になります。 $a \wedge b'$ の主フィルターは適切なので、限外フィルター $U$ 内にあります。次に、$a \in U$ と $b' \in U$、つまり $b \notin U$ です。つまり、$U \in s(a) \setminus s(b)$、および$s(a) \neq s(b)$です。
:::

::: lean thm:bool-stone
:::

マップ $s$ は、$B$ の **ストーン表現** です。有限 $B$ の場合、限外フィルターは原子の主要なフィルターであり、$s$ は @thm:bool-finite-representation のマップ $h$ です。 $\mathcal{L}_V$ の場合、$X$ は $V$ 上の真理の代入のセットであり、$s([\varphi])$ は $\varphi$ を満たす代入のセットです。したがって、各式はそれを満たす代入のセットによって表され、第 1 章と同様に、命令 $\models$ は代入のセットを含むことになります。

::: check chk:bool-ultrafilters
1. $\mathcal{P}(\{a, b, c\})$の限外フィルターを一覧表示します。
2. $\{A \subseteq \{a, b, c\} : a \in A \text{ and } b \in A\}$はフィルターですか？限外濾過フィルターですか？
3. $\mathcal{L}_{\{p, q\}}$ では、どのウルトラフィルターが割り当て $p = 1$、$q = 0$ に一致しますか?含まれている原子に名前を付けます。
:::
