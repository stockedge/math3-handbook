---
title: カテゴリーと対策
---

実数のセットは 2 つの方法で小さくなる可能性があります。1 つは貧弱な場合 (@def:baire-meagre)、もう 1 つはメジャー ゼロの場合 (@def:leb-measure-zero) です。どちらも他方を意味するものではありません。このセクションでは、分析セットが両方の概念に対して適切に動作することを 1 つの証明で示します。選択公理を使用します。

## 小さなエラーまでは良好なセットアップ

::: definition def:dsdt-baire-property (バイレの財産)
対称差 $A \mathbin{\triangle} O$ がわずかであるような開集合 $O$ がある場合、集合 $A \subseteq X$ は **Baire の性質** を持ちます。
:::

各 Borel セットにはこの特性があります。オープンセットにはそれがあります。 $A \mathbin{\triangle} O$ がわずかな場合、$A$ の補数は $(A \mathbin{\triangle} O) \cup (\overline{O} \setminus O)$ のサブセットだけ開集合 $X \setminus \overline{O}$ とは異なり、開集合の境界 $\overline{O} \setminus O$ はどこにも密ではありません。可算和集合の場合は、開集合の和集合を使用します。

測度については、測度理論に属する 1 つの事実が必要です。ボリューム N6 はメジャーを構築します。ここでは文献 [@oxtoby1980; @kechris1995, Section 17] から引用します。

> *コインのメジャー。* ビットの有限シーケンス $s$ ごとに、$\mathcal{C}$ と $\mu([s]) = 2^{-\operatorname{len}(s)}$ のボレル集合に、可算加算関数 $\mu$ が 1 つだけあります。可算加法とは、素集合の場合は $\mu(\bigcup_i B_i) = \sum_i \mu(B_i)$、$B_0, B_1, \dots$ を意味します。各 Borel セット $B$ および各 $\varepsilon > 0$ には、$\mu(O) < \mu(B) + \varepsilon$ を含むオープン セット $O \supseteq B$ があります。

したがって、$\mu([s])$ は、公正なコインが $s$ のビットを与える確率です。集合 $A \subseteq \mathcal{C}$ は、任意の小さなメジャーの Borel 集合に含まれる場合、*空集合* になります。次に、それは Borel メジャー セット $0$ に含まれます。 $A \mathbin{\triangle} B$ が何らかの Borel 集合 $B$ に対して空集合であり、その後 $\mu(A) = \mu(B)$ である場合、集合 $A \subseteq \mathcal{C}$ は *測定可能* です。

これは、$[0, 1]$ のルベーグ可測性と同じです。 2 進数は $\mathcal{C}$ を $[0, 1]$ にマップし、$[s]$ は $2^{-\operatorname{len}(s)}$ の長さの間隔になります。 2 つのプリイメージを持つ点は数えられる限り多くのみです。そして、集合は、零集合 [@oxtoby1980] までのボレル集合であれば、正確にルベーグ可測です。

## 両方の証拠が 1 つ

$\mathcal{I}$ を $X$ のサブセットのファミリーとする。それがそのメンバーの各サブセットとそのメンバーの可算和集合を含む場合、それは *σ-理想* です。さらに 2 つの特性を持つ σ イデアルを考えます。

1. $\mathcal{I}$ の各メンバーは、$\mathcal{I}$ 内の Borel セットに含まれます。
2. $\mathcal{I}$ にないペアごとに素なボレル集合の各族は可算です。

$\mathcal{I}$ のメンバーによる Borel セットと異なる場合、そのセットは *$\mathcal{I}$ 測定可能*です。

::: lemma lem:dsdt-two-ideals (2つのケース)
$X$ の貧弱なサブセットと $\mathcal{C}$ のヌル集合は、特性 1 と 2 を持つ σ イデアルです。貧弱なセットの場合、「$\mathcal{I}$ 測定可能」は「Baire の特性を持つ」ことを意味します。
:::

::: proof
*貧弱な集合。* 貧弱な集合は、どこにも密度のない閉じた集合の可算和集合に含まれます。これにより、プロパティ 1 が得られます。プロパティ 2 では、$(B_i)_{i \in I}$ を、メジャーではない素のボレル集合とします。 $B_i \mathbin{\triangle} O_i$ がわずかになるようなオープン セット $O_i$ を選択します。続いて$O_i \ne \emptyset$。 $i \ne j$ の場合、$B_i \cap B_j = \emptyset$ 以来、開集合 $O_i \cap O_j$ はわずかです。したがって、ベア圏定理 (@thm:baire-category) により空になります。各 $O_i$ には基本セット $[s]$ が含まれており、これらの数は数えられるほどしかありません。したがって、$I$ は可算です。各 Borel 集合は Baire のプロパティを持っているため、最後の主張は真実です。

*NULL セット。* プロパティ 1 は定義の一部です。 $(B_i)_{i \in I}$ を正の測度の素のボレル集合とする。各 $n \ge 1$ について、合計が最大 $1$ であるため、そのうちの最大 $n$ は少なくとも $1/n$ の測定値を持ちます。したがって、$I$ は可算です。
:::

::: lemma lem:dsdt-envelope (封筒)
$\mathcal{I}$ を特性 1 と 2 を持つ $X$ 上の σ イデアルとします。各セット $A \subseteq X$ に対して、各ボレル セット $B \supseteq A$ の $\hat{A} \setminus B \in \mathcal{I}$ となるようなボレル セット $\hat{A} \supseteq A$ があります。
:::

::: proof
Zorn の補題により、$\mathcal{I}$ に含まれず、$A$ を満たさないペアごとに素な Borel 集合の最大族が存在します。これはプロパティ 2 によって数えられます。$\hat{A}$ をその和集合の補数とします。 $A$が入ったボレルセットです。 $B \supseteq A$ を Borel セットとします。セット $\hat{A} \setminus B$ は Borel であり、$A$ と一致せず、ファミリーのすべてのメンバーから切り離されています。 $\mathcal{I}$ にない場合は、ファミリーに追加できます。
:::

::: theorem thm:dsdt-baire-property (分析セットは定期的です)
$\mathcal{I}$ を、プロパティ 1 と 2 を持つ $\mathcal{N}$ または $\mathcal{C}$ 上の理想σ とします。すると、各分析セットは $\mathcal{I}$ 測定可能になります。特に、実数の各解析および各共解析セットはベアの特性を持ち、$\mathcal{C}$ の各解析および各共解析サブセットは測定可能です。
:::

::: proof
$A$ を分析的とし、@lem:dsdt-tree-form のようなツリー $T$ を使用します。 $t \in \omega^{<\omega}$の場合は
$$ A_t = \{x : (x, y) \in [T] \text{ for some } y \supseteq t\} , \qquad C_t = \{x : (x \restriction \operatorname{len}(t), t) \in T\} . $$ {#eq:dsdt-個}
次に$A_\emptyset = A$と$A_t \subseteq C_t$。 $x$ の項は有限個しかカウントされないため、集合 $C_t$ は開いた状態と閉じた状態になります。 @lem:dsdt-envelope からのエンベロープを $B_t = \hat{A_t} \cap C_t$ にします。つまり、$B_t$は$A_t \subseteq B_t \subseteq C_t$とのBorelセットです。

*エラー。* $A_t = \bigcup_n A_{t^\frown n} \subseteq \bigcup_n B_{t^\frown n}$ があり、最後のセットは Borel です。したがって、エンベロープの性質により、セットは
$$ N_t = B_t \setminus \bigcup_{n \in \omega} B_{t^\frown n} $$ {#eq:dsdt-errors}
$\mathcal{I}$にあります。 $t$ は可算数しかないため、$N = \bigcup_t N_t$ は $\mathcal{I}$ に含まれます。

*その他のエラーはありません。* $B_\emptyset \setminus N \subseteq A$ であると主張します。 $x \in B_\emptyset \setminus N$にしましょう。 $x \notin N_\emptyset$として、$x \in B_{(y_0)}$を備えた$y_0$があります。 $x \notin N_{(y_0)}$として、$x \in B_{(y_0, y_1)}$を備えた$y_1$などがあります。これにより、すべての $n$ に対して $x \in B_{y \restriction n} \subseteq C_{y \restriction n}$ を含む $y \in \mathcal{N}$ が得られます。したがって、すべての $n$、および $x \in A$ は $(x \restriction n, y \restriction n) \in T$ になります。

したがって、$B_\emptyset \setminus N \subseteq A \subseteq B_\emptyset$ および $A$ は、$\mathcal{I}$ のメンバーによる Borel セット $B_\emptyset$ とは異なります。共解析セットの場合は補数を受け取ります。
:::

ツリーをたどって各ノードの小さなエラーを無視すると、ノードの数は数えられるほどしかありません。最初は $A_t$ のピースが測定可能かどうかわからないため、エンベロープが必要になります。

::: example ex:dsdt-flips (小さな集合のテスト)
$x'$ が $x$ と有限の箇所でのみ異なる場合に、$x \in A$ が $x' \in A$ を意味する場合、セット $A \subseteq \mathcal{C}$ は *有限変化下で不変* です。無限に多くの 1 を持つシーケンスの集合 $P$ は一例です。

このような $A$ に Baire のプロパティを持たせます。その場合、$A$ は貧弱であるか、その補数が貧弱です。 $A$ が貧弱でない場合、オープン $O \ne \emptyset$ に対して $A \mathbin{\triangle} O$ は貧弱です。したがって、一部の $s$ では、セット $[s] \setminus A$ はわずかです。 $s$ と同じ長さの各 $t$ について、最初のビットの交換により、$[s]$ が $[t]$ にマップされ、わずかなセットが保存され、$[s] \setminus A$ が $[t] \setminus A$ にマップされます。したがって、$\mathcal{C} \setminus A$ は、貧弱な集合の有限和集合です。

したがって、この不変性を持つ分析セットには中間的な方法はありません。この尺度については、同様の法則が当てはまります。$\mu(A)$ は $0$ または $1$ です。
:::

これはどこまで行きますか？証明には $\omega$ 上のツリーが必要です。 $\boldsymbol{\Sigma}^1_2$ セットには同様のツリーがありますが、不可算順序数 (セクション 11.5) に基づいており、$\aleph_1$ の小さなセットの和集合は小さい必要はありません。セクション 11.6 は、これが証明の弱点ではないことを示しています。ZFC に一貫性がある場合、ZFC は次のレベルの定理を証明できません。

::: check chk:dsdt-regularity
1. @ex:dsdt-infinitely-many の集合 $P$ がベアの性質を持つことを示す開集合 $O$ はどれですか?
2. $\mathcal{I}$ を $\mathcal{C}$ の可算サブセットのファミリーとします。プロパティ 1 と 2 のどちらが失敗しますか?
3. $\hat{A}$ と $A^*$ を $A$ の 2 つのエンベロープとする。 $\hat{A} \mathbin{\triangle} A^* \in \mathcal{I}$ を表示します。
4. @thm:dsdt-baire-property の証明は、$T$ が $\omega \times \omega_1$ 上ではなく、$\omega \times \omega$ 上のツリーであることをどこで使用していますか?
:::
