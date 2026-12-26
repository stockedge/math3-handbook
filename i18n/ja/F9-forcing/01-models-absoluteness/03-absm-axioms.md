---
title: 推移的クラスの公理
---

推移的クラスの場合、各公理はクラス内にどの集合が存在するかに関する質問になります。このセクションでは質問のリストを示し、$H(\kappa)$ のセットについての回答を示します。

## 推移性がもたらすもの

$x \in M$ および $y \in x$ が $y \in M$ (セットの場合は @def:zrel-transitive) を暗黙的に示す場合、クラス $M$ は推移的です。したがって、「$z \in x$ ごと」は、$M$ と $x \in M$ の場合の $\mathbf{V}$ で同じ意味になります。この発言により、次のステートメントは、$M$ の要素 $x, y, z$ について、推移的クラス $M$ においても $\mathbf{V}$ と同じ意味になります。

- $x \subseteq y$、つまり $\forall z \in x\, (z \in y)$;
- $x = \emptyset$、つまり $\forall z \in x\, (z \ne z)$;
- $z = \{x, y\}$、$y = \bigcup x$、$y = x \cup \{x\}$。

セクション 1.4 では、すべての量化子が $\exists z \in x$ または $\forall z \in x$ の形式を持つ式ごとにこれを証明します。その証明ではこのセクションは使用されません。

::: proposition prop:absm-axiom-tests (公理のテスト)
$M$ を空ではない推移的クラスとしましょう。

1. 拡張性と基礎は $M$ に当てはまります。
2. 各式 $\varphi(x, \bar{p})$ およびすべての $A, \bar{p} \in M$ について、集合 $\{x \in A : \varphi^M(x, \bar{p})\}$ が $M$ にある場合にのみ、$M$ で分離が真となります。 $M$ の各要素の各サブセットが $M$ にあれば十分です。
3. すべての $a, b \in M$ に対して、$a \in c$ および $b \in c$ を含む $c \in M$ が存在する場合にのみ、$M$ でペアリングが真になります。
4. 各 $A \in M$ に $u \in M$ と $\bigcup A \subseteq u$ が存在する場合にのみ、$M$ で和集合が真になります。
5. 各 $A \in M$ に $p \in M$ と $\mathcal{P}(A) \cap M \subseteq p$ が存在する場合にのみ、$M$ でパワー セットが true になります。
6. 各式 $\psi(x, y, \bar{p})$ およびすべての $A, \bar{p} \in M$ に次の条件が当てはまる場合にのみ、$M$ で置換が真となります。各 $x \in A$ に対して、$\psi^M(x, y, \bar{p})$ を持つ $y \in M$ が 1 つだけ存在する場合、一部の $B \in M$ にはこれらすべての $y$ が含まれます。
7. $\omega \in M$ の場合、$M$ では無限大が true になります。 $M$ で無限と分離が真の場合、$\omega \in M$ になります。
8. 空ではないセットの各セット $A \in M$ に選択関数 $f \in M$ がある場合にのみ、$M$ で選択が true になります。

$M$ でも分離が真であれば、パート 3 ～ 5 のセットを正確に取得できます。条件は $\{a, b\} \in M$、$\bigcup A \in M$、および $\mathcal{P}(A) \cap M \in M$ です。
:::

::: proof
*パート 1.* $x, y \in M$ が $M$ と同じ要素を持つようにします。 $x$ と $y$ のすべての要素は $M$ にあるため、$x$ と $y$ は同じ要素を持ち、$x = y$ になります。基礎として、$x \in M$ を空にしないようにします。 $\mathbf{V}$ の基盤は、$y \cap x = \emptyset$ で $y \in x$ を提供します。次に、$y \in M$ ですが、$y$ と $x$ の両方に $z \in M$ はありません。

*第 2 部から第 6 部* 各公理を相対化して簡略化します。パート 2 では、相対化された公理は、すべての $x \in M$ に対して、$x \in A$ および $\varphi^M(x, \bar{p})$ の場合に限り、$x \in b$ となるように $b \in M$ を要求します。 $b \subseteq M$、$A \subseteq M$と同様、$b$のセットは$\{x \in A : \varphi^M(x, \bar{p})\}$となります。パート 3 には、$M$ を超える量化子を除いて量化子がありません。パート 4 では、相対化公理は次の条件で $u \in M$ を要求します。すべての $y, x \in M$、$x \in y \in A$ の場合は $x \in u$。 $M$は推移的であるため、$x \in y \in A$の後に「$x, y \in M$」が続きます。パート 5 では、公理は $x \in M$ と $x \subseteq A$ のそれぞれを含む $p \in M$ を要求します。第 6 部は相対化された公理です。

*パート 7.* $\omega \in M$ の場合、各 $n \in \omega$ は $M$ に含まれます。 「$I$ は帰納的です」というステートメントは、一部の $e \in I$ が空であり、各 $x \in I$ について一部の $y \in I$ が $x \cup \{x\}$ に等しいことを示しています。したがって、$M$ と $\mathbf{V}$ では同じ意味があり、$\omega$ は $M$ では帰納的です。逆に、$I \in M$ を $M$ で誘導性とします。次に、$I$は誘導性、$\omega \subseteq I$です。自然数は、$\in$ によって線形に順序付けされた推移的な集合であり、空でない各要素、および空でない場合は集合自体も後続になります。このステートメント内のすべての量化子の範囲は、セットの要素またはセットの要素全体にわたっています。したがって、集合 $I$ を $M$ で分離すると、$\omega \in M$ が得られます。

*パート 8.* 「$f$ は $A$ の選択関数です」は、$f$ のペア、その座標、および $A$ の要素に関する記述です。 $f$ と $A$ が存在する場合、それらはすべて $M$ に存在するため、ステートメントは $M$ でも同じ意味になります。

命題の最後の文はパート 2 から続きます。$\{a, b\}$ は $c$ から切り出され、$\bigcup A$ は $u$ から切り出され、$\mathcal{P}(A) \cap M$ は $p$ から切り出されます。
:::

この証明では、$\mathbf{V}$ の基礎を 2 回使用します。パート 1 の公理自体と、パート 7 で、$\in$ による線形順序を適切な順序にします。冪集合の場合、$M$ は *$M$ が持つ * $A$ のサブセットのみを必要とします。

::: example ex:absm-v4-tests ($V_4$ の公理)
集合 $V_4$ には、$V_3$ のサブセットである 16 個の要素があり、推移的です。

- 分離は真です。$V_3$ のサブセットのサブセットは、$V_3$ のサブセットです。
- ペアリングが間違っています。 $a \in c \in V_4$の場合は$a \in V_3$。したがって、$a = V_3$ の場合、$c \in V_4$ には $a$ が含まれません。
- Union は true です。$A \in V_4$ には $\bigcup A \subseteq V_2$ があり、$u = V_2$ は $V_4$ 内にあります。
- 冪集合が false です。$A = V_3$ の 16 個のサブセットすべてが $V_4$ にあり、$V_4$ の要素には 16 個の要素がありません。
- 置き換えは誤りです。 $A = 1 = \{0\}$ とし、$\psi(x, y)$ を $y = p$ とし、パラメーター $p = V_3$ を指定します。セット $B$ には $V_3$ が含まれている必要があり、$V_4$ の要素は含まれません。
- 無限大は偽です。
- 選択は誤りです。セット $A = \{\{1\}\}$ は $V_4$ にあり、その選択関数は $\{(\{1\}, 1)\}$ です。 $(\{1\}, 1)$ のペアはランク 4 なので、$V_4$ にも含まれません。

別の選択形式では、厳密に 1 つの要素内で互いに素な空でないセットのファミリーの各メンバーを満たすセットを要求します。このようなセットは $\bigcup A$ 内に存在するため、この形式は $V_4$ にも当てはまります。 2 つの形式が同等であることを証明するには順序付きペアが必要ですが、$V_4$ には順序付きペアが少なすぎます。
:::

@fig:absm-axiom-table は 5 セット分の答えを集めます。 $V_\omega$、$V_{\omega + \omega}$、$V_\kappa$ の列は F3: @thm:zfc-hf-model、@prop:cum-zermelo-model、@thm:cum-inaccessible-model にあります。次は$H(\omega_1)$のコラムです。

::: figure fig:absm-axiom-table {fig=f9-absm-axiom-table width=0.95}
5 つの推移的なセットの ZFC の公理。塗りつぶされた円盤はその集合内で公理が真であることを意味し、空の四角形はその公理が偽であることを意味します。最後の列の $\kappa$ はアクセスできない基数です。
:::

## $\kappa$ セットよりも少ないセットから構築されたセット

ステージ $V_\alpha$ はセットのランクを制限します。また、構築に必要なセットの数を制限することもできます。推移閉包 $\operatorname{TC}(x)$ は、$x$ の要素、その要素などのセット (@def:cum-transitive-closure) です。

::: definition def:absm-h-kappa (遺伝的基数)
セット $x$ の **継承基数** は、基数 $|{\operatorname{TC}(x)}|$ です。無限基数 $\kappa$ の場合、次のようにします。
$$ H(\kappa) = \{x : |{\operatorname{TC}(x)}| < \kappa\} . $$ {#eq:absm-h-kappa}
$H(\omega_1)$ の要素は、*遺伝的に数えられる* セットです。
:::

たとえば、$\operatorname{TC}(\{\omega_1\}) = \{\omega_1\} \cup \omega_1$。したがって、セット $\{\omega_1\}$ には 1 つの要素があり、その継承基数は $\aleph_1$ です。 $H(\omega_1)$にはありません。 $\omega$ の各サブセットは $H(\omega_1)$ にあり、それぞれの可算順序数も同様です。 $\kappa = \omega$ については、新しいものは何もありません: $H(\omega) = V_\omega$ (@exr:absm-h-omega)。

::: lemma lem:absm-h-kappa (Properties of $H(\kappa)$)
$\kappa$ を無限基数とします。

1. $H(\kappa) \subseteq V_\kappa$。特に$H(\kappa)$はセットです。
2. $H(\kappa)$ は推移的であり、各要素の各サブセットと $H(\kappa) \cap \mathbf{Ord} = \kappa$ が含まれます。
3. $\kappa$ が通常の場合、$x \subseteq H(\kappa)$ および $|x| < \kappa$ の場合に限り、$x \in H(\kappa)$ になります。
:::

::: proof
*パート 1.* まず、各セット $x$ および各 $\beta < \operatorname{rank}(x)$ について、一部の $y \in \operatorname{TC}(x)$ がランク $\beta$ を持つことを示します。 $\in$-誘導(@thm:cum-epsilon-induction)を使用します。 $\beta < \operatorname{rank}(x) = \sup\{\operatorname{rank}(y) + 1 : y \in x\}$にしましょう。一部の$y \in x$には$\beta \le \operatorname{rank}(y)$があります。 $\beta = \operatorname{rank}(y)$ の場合、$y$ が必要なセットです。 $\beta < \operatorname{rank}(y)$ の場合、仮説では $\operatorname{TC}(y) \subseteq \operatorname{TC}(x)$ になります。したがって、ランクは $\operatorname{TC}(x)$ のサブセットを順序数の $\operatorname{rank}(x)$ および $|\operatorname{rank}(x)| \le |{\operatorname{TC}(x)}|$ にマップします。 $x \in H(\kappa)$の場合は$|\operatorname{rank}(x)| < \kappa$、つまり$\operatorname{rank}(x) < \kappa$と$x \in V_\kappa$です。

*パート 2.* $y \in x$ または $y \subseteq x$ の場合は、$\operatorname{TC}(y) \subseteq \operatorname{TC}(x)$。これにより、最初の 2 つの主張が得られます。順序数の場合、$\operatorname{TC}(\alpha) = \alpha$、および $\alpha < \kappa$ の場合は $|\alpha| < \kappa$。

*パート 3.* $x \in H(\kappa)$ の場合、パート 2 で $x \subseteq H(\kappa)$、そして $|x| \le |{\operatorname{TC}(x)}| < \kappa$。逆に、$x \subseteq H(\kappa)$を$|x| < \kappa$とします。 $\operatorname{TC}(x) = x \cup \bigcup_{y \in x} \operatorname{TC}(y)$があります。 $y \in x$ の基数 $|{\operatorname{TC}(y)}|$ は、$\kappa$ より下の $\kappa$ 順序数よりも小さくなります。 $\kappa$ は正規であるため、いくつかの基数 $\mu < \kappa$ (@lem:cof-bounded) によって制限されます。 $\kappa = \omega$の場合は自然数をとります。次に、@thm:crd-union-boundによる$|{\operatorname{TC}(x)}| \le |x| + |x| \cdot \mu < \kappa$。
:::

::: theorem thm:absm-h-kappa (The model $H(\kappa)$)
$\kappa$ を通常の不可算基数とします。この場合、べき乗集合公理を除く ZFC の各公理は $H(\kappa)$ で真になります。
:::

::: proof
$H(\kappa)$の場合は$H$と書きます。これは空ではない推移集合であるため、@prop:absm-axiom-tests を @lem:absm-h-kappa とともに使用できます。

*拡張性と基礎*は命題のパート 1 です。 $H$ にはその各要素の各サブセットが含まれるため、*分離* は true です。 *ペアリング:* $a, b \in H$ の場合、セット $\{a, b\}$ は最大 2 つの要素を持つ $H$ のサブセットであるため、$H$ に含まれます。 *結合:* $A \in H$ の場合、$\operatorname{TC}(\bigcup A) \subseteq \operatorname{TC}(A)$、つまり $\bigcup A \in H$。 *無限:* $\operatorname{TC}(\omega) = \omega$ は可算、$\kappa$ は不可算なので、$\omega \in H$。

*置換。* $A \in H$ と $\psi^H$ に、各 $x \in A$ をセットの $F(x) \in H$ に送信する関数を定義させます。 $\mathbf{V}$に置き換えると、セット$B = \{F(x) : x \in A\}$が存在します。これは、$H$ および $|B| \le |A| < \kappa$ のサブセットです。補題のパート 3 によると、$B \in H$。

*選択* $A \in H$ を空でないセットのセットとする。 $\mathbf{V}$ の選択により、$A$ の選択関数 $f$ があります。 $(X, f(X))$と$X \in A$、$f(X) \in X$のペアセットです。両方の座標は $H$ にあるため、ペアリングの手順を 2 回使用すると、各ペアは $H$ になります。 $|f| = |A| < \kappa$も。ということで$f \in H$。
:::

証明では補題のパート 3 を使用し、ペアリング、置換、および選択に $\kappa$ が規則的になるようにします。次の例に示すように、交換のみが必要です。 $H(\kappa)$ は集合であるため、ZFC は「$(H(\kappa), \in)$ はべき乗集合公理のない ZFC のモデルである」という 1 つの文を証明します。

::: example ex:absm-h-singular (特異な枢機卿)
共終性 $\omega$ を持つ $\kappa = \aleph_\omega$ とします。補助定理の部分 1 と 2 は依然として有効です。集合 $\{\omega_n : n \in \omega\}$ は、$H(\aleph_\omega)$ の可算部分集合です。その推移的クロージャーには各 $\omega_n$ がサブセットとして含まれているため、サイズは $\aleph_\omega$ であり、セットは $H(\aleph_\omega)$ にはありません。ただし、関数 $n \mapsto \omega_n$ は $H(\aleph_\omega)$ で定義できます。これは、このセットには $\aleph_\omega$ より下の順序数間の各全単射が含まれており、正しい基数があるためです。したがって、$H(\aleph_\omega)$ では置換は false になります。おそらく累乗集合を除いて、他の公理は真です。ペアリングと選択のために、$\operatorname{TC}(\{a, b\})$ と $\operatorname{TC}(f)$ の要素を数えます。
:::

## べき乗集合の公理が真の場合

$H(\omega_1)$ では、べき乗集合の公理は false です。 $\omega$ の各サブセットは遺伝的に数えられるため、$\mathcal{P}(\omega) \subseteq H(\omega_1)$ となります。 $p \in H(\omega_1)$ と $\mathcal{P}(\omega) \subseteq p$ のセットは可算可能ですが、$\mathcal{P}(\omega)$ は不可です。

::: proposition prop:absm-h-kappa-power (Power set in $H(\kappa)$)
$\kappa$ を通常の不可算基数とします。冪集合公理は、$\kappa$ がアクセスできない場合にのみ、$H(\kappa)$ で真となります。この場合は$H(\kappa) = V_\kappa$です。したがって、$\kappa$ がアクセスできない場合、$H(\kappa)$ はまさに ZFC のモデルになります。
:::

::: proof
公理が $H(\kappa)$ で真であるとします。また、$\mu < \kappa$ を基数とします。次に、$\mu \in H(\kappa)$、および $\mu$ のすべてのサブセットが $H(\kappa)$ にあります。つまり、$p \in H(\kappa)$ と $\mathcal{P}(\mu) \subseteq p$、および $2^\mu \le |p| < \kappa$ があります。したがって、$\kappa$ は強力な制限であり、アクセスできません (@def:cum-inaccessible)。

逆に、$\kappa$ をアクセス不能にし、$A \in H(\kappa)$ にします。 $A$ の各サブセットは $H(\kappa)$ にあり、そのうちの $2^{|A|} < \kappa$ があります。ということで、@lem:absm-h-kappaのパート3による$\mathcal{P}(A) \in H(\kappa)$。

アクセスできない $\kappa$ に対して $V_\kappa \subseteq H(\kappa)$ を示すことは残っています。 $x \in V_\kappa$ の場合、$\alpha < \kappa$ の場合は $x \in V_\alpha$、$V_\alpha$ は推移的であるため、$\operatorname{TC}(x) \subseteq V_\alpha$ になります。 @thm:cum-inaccessible-model の前の F3 のテキストは $|V_\alpha| < \kappa$ を示しています。つまり$x \in H(\kappa)$。
:::

単数形の $\kappa$ の場合、最後の文は false になる可能性があります。あるステージ $V_\alpha$ が ZFC のモデルである場合、そのような最小の $\alpha$ は、各 $\beta < \kappa$ の $|V_\beta| < \kappa$ 以降、共ファイナリティ $\omega$ (@exr:absm-least-model) の基数 $\kappa$、および $H(\kappa) = V_\kappa$ になります。

::: check chk:absm-axioms
1. $M = \{0, 1, 2, \dots\} = \omega$ にしましょう。 $M$ では、ペアリング、結合、分離の公理のうちどれが当てはまりますか?
2. $\mathbb{R}$は$H(\omega_1)$にありますか？それぞれの実数は、有理数の一部として $H(\omega_1)$ にありますか?
3. $H(\omega_1)$ では真、$V_{\omega + \omega}$ では偽となる公理はどれですか?それを示すセットを提供します。
:::
