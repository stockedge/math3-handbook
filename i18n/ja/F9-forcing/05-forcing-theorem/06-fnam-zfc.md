---
title: 拡張子は ZFC を満たす
---

$\dot{c}$ を新しいセット $c \subseteq \omega$ の名前とし、$\varphi(n)$ を「$n$ は偶数で、$n \in \dot{c}$」とします。セットの$\{n : \varphi(n) \text{ is true in } M[G]\}$は$M[G]$ですか？ $M$ に名前がある場合、それはそうです。 $\{(\check{n}, p) : p \Vdash \varphi(\check{n})\}$を使用します。強制法定理は、これが $M$ の要素であり、その値が正しいことを示します。このセクションでは、ZFC の各公理について同じことを行います。

## 各公理の名前

::: theorem thm:fnam-zfc (汎用拡張の ZFC)
1. $M$ を ZFC の可算推移モデルとし、$\mathbb{P} \in M$ を強制法ポーズセットとし、$G$ を $M$ 上の $\mathbb{P}$ 上のジェネリックとする。したがって、$M[G]$ は ZFC の可算推移モデルになります。
2. ZFC の公理の有限リスト $\Delta$ ごとに、ZFC が次のことを証明するような ZFC の公理の有限リスト $\Lambda$ が存在します。 $M$ を $\Lambda$ の可算推移モデルとし、$\mathbb{P} \in M$ を強制法ポーズセットとし、$G$ を $M$ 上の $\mathbb{P}$ 上のジェネリックとする。したがって、$\Delta$ のすべての文は $M[G]$ で true になります。
:::

*証明の計画* @thm:fnam-extension により、$M[G]$ は可算かつ推移的です。したがって、@prop:absm-axiom-tests は、各公理について、どの集合が $M[G]$ になければならないかを示します。 $M$ で名前を付けるとすぐに、セットは $M[G]$ になります。ほとんどの公理では、名前は $\mathbb{1}$ という条件を持つエントリで構成されており、値が大きすぎる可能性があります。分離は、私たちが早い段階で証明し、その後、それを減らします。 @fig:fnam-comprehensionは分離用の名称を示します。そのエントリの条件は強制法関係で求められます。

::: figure fig:fnam-comprehension {fig=f9-fnam-comprehension width=0.8}
式 $\varphi$ が $\{\sigma_G, \rho_G, \pi_G\}$ から選択するサブセット $B$ の名前。各行はドメインの名前です。行の色付きの部分は、「この名前の値は $\tau_G$ にあり、プロパティ $\varphi$ を持つ」ことを強制法する条件のセットです。新しい名前のエントリは、色付きの部分の行と条件のペアです。汎用フィルターは 1 行目と 3 行目の色付き部分に一致するため、$B$ には要素 $\sigma_G$ と $\pi_G$ が含まれます。
:::

::: proof
*拡張性と基礎。* これらは空ではないすべての推移集合に当てはまります。

*ペアリング* 名前 $\sigma, \tau \in M^{\mathbb{P}}$ の場合、名前 $\operatorname{up}(\sigma, \tau) = \{(\sigma, \mathbb{1}), (\tau, \mathbb{1})\}$ は $M$ にあり、その値は $\{\sigma_G, \tau_G\}$ です。

*分離* $\varphi(x, \bar{y})$ を数式、$\tau, \bar{\rho}$ を $M^{\mathbb{P}}$ の名前、$B = \{x \in \tau_G : \varphi(x, \bar{\rho}_G) \text{ is true in } M[G]\}$ とします。 $B \in M[G]$が必要です。しましょう
$$ \nu = \{(\sigma, p) \in \operatorname{dom}(\tau) \times \mathbb{P} : p \Vdash \sigma \in \tau \wedge \varphi(\sigma, \bar{\rho})\} . $$ {#eq:fnam-分離}
@thm:fnam-definability と $M$ での分離により、$\nu \in M$ があり、$\nu$ は名前です。 $\nu_G = B$を表示します。 $\nu_G$ の要素は、$(\sigma, p) \in \nu$ および $p \in G$ を含む $\sigma_G$ です。強制法の定義により、$M[G]$ では $\sigma_G \in \tau_G$ と $\varphi(\sigma_G, \bar{\rho}_G)$ が真になります。ということで$\sigma_G \in B$。逆に、$B$ の要素は、一部の $\sigma \in \operatorname{dom}(\tau)$ では $\sigma_G$ になります。 @thm:fnam-truth によって、一部の $p \in G$ は $\sigma \in \tau \wedge \varphi(\sigma, \bar{\rho})$ を強制法します。つまり、$(\sigma, p) \in \nu$と$\sigma_G \in \nu_G$です。

*Union.* $\tau \in M^{\mathbb{P}}$ の場合は $\nu = \{(\rho, \mathbb{1}) : \rho \in \operatorname{dom}(\sigma) \text{ for some } \sigma \in \operatorname{dom}(\tau)\}$ とします。 $y \in x \in \tau_G$ の場合、$\sigma \in \operatorname{dom}(\tau)$ では $x = \sigma_G$、$\rho \in \operatorname{dom}(\sigma)$ では $y = \rho_G$ になります。つまり$\bigcup \tau_G \subseteq \nu_G$。

*冪集合。* $\tau \in M^{\mathbb{P}}$ とし、$S$ を $M$ にある $\operatorname{dom}(\tau) \times \mathbb{P}$ のすべてのサブセットのセットとします。 $M$で設定されたべき乗によって$M$にあり、その要素は名前です。 $\nu = S \times \{\mathbb{1}\}$にしましょう。 $\nu_G$ には、$x \subseteq \tau_G$ を含むすべての $x \in M[G]$ が含まれると主張します。 $x = \rho_G$ を $\rho \in M^{\mathbb{P}}$ にして、
$$ \mu = \{(\sigma, p) \in \operatorname{dom}(\tau) \times \mathbb{P} : p \Vdash \sigma \in \rho\} . $$ {#eq:fnam-power}
次に、$\mu \in S$、$\mu_G \subseteq \rho_G$。 $y \in x$ の場合は $y \in \tau_G$、つまり $y = \sigma_G$ と $\sigma \in \operatorname{dom}(\tau)$。 @thm:fnam-truth によって、一部の $p \in G$ は $\sigma \in \rho$ を強制法するため、$y \in \mu_G$ になります。したがって、$x = \mu_G \in \nu_G$。 $\rho$ という名前は、$M$ 内のどこにでも使用できます。同じセットの新しい名前 $\mu$ は、固定セット $S$ にあります。

*置換* $\varphi(x, y, \bar{z})$ を式、$\tau, \bar{\rho}$ を $M^{\mathbb{P}}$ の名前とします。各 $x \in \tau_G$ に対して、$\varphi(x, y, \bar{\rho}_G)$ が $M[G]$ で true となるような $y \in M[G]$ が 1 つだけあると仮定します。私たちは$M$で働いています。 $\sigma \in \operatorname{dom}(\tau)$ および $p \in \mathbb{P}$ の場合、$\alpha(\sigma, p)$ を最小順序数の $\alpha$ とし、ある名前 $\pi \in V_\alpha$ が $p \Vdash \varphi(\sigma, \pi, \bar{\rho})$ を持つようにし、そのような名前が存在しない場合は $\alpha(\sigma, p) = 0$ とします。 $M$ に置き換えることにより、これらの順序数には上限 $\gamma$ が設定されます。 $S$ を $V_\gamma$ のすべての名前のセットとし、$V_\gamma$ は $M$ で読み取られ、$\nu = S \times \{\mathbb{1}\}$ とします。

ここで、$x \in \tau_G$、$x = \sigma_G$ と $\sigma \in \operatorname{dom}(\tau)$、および $y = \pi_G$ をそれに属するセットとします。一部の $p \in G$ は $\varphi(\sigma, \pi, \bar{\rho})$ を強制法します。したがって、$p \Vdash \varphi(\sigma, \pi', \bar{\rho})$ を含む $\pi' \in S$ という名前があります。この場合、$y$ が唯一のそのようなセットであるため、$M[G]$ および $\pi'_G = y$ では $\varphi(x, \pi'_G, \bar{\rho}_G)$ が true になります。ということで$y \in \nu_G$。

*無限大* $\omega \in M \subseteq M[G]$ があります。

*選択* $\tau \in M^{\mathbb{P}}$ にしましょう。まず、$M[G]$ には、$\tau_G$ のすべての要素が $f$ の値となるような、順序数 $\alpha$ 上の関数 $f$ が含まれていることを示します。 $M$ の選択により、$M$ にはリスト $\operatorname{dom}(\tau) = \{\sigma_\xi : \xi < \alpha\}$ があります。しましょう
$$ \dot{f} = \{(\operatorname{op}(\check{\xi}, \sigma_\xi), \mathbb{1}) : \xi < \alpha\} . $$ {#eq:fnam-choice}
その値は $f = \{(\xi, (\sigma_\xi)_G) : \xi < \alpha\}$ で、$\tau_G$ の各要素は $(\sigma_\xi)_G$ です。ここで、$A \in M[G]$ を空でない集合の集合とし、$\bigcup A$ に対してそのような $f$ をとります。 $x \in A$ の場合は、$f(\xi) \in x$ で最小の $\xi$ を $h(x) = f(\xi)$ にします。次に、$h$ は選択関数であり、証明した公理によると $h \in M[G]$ です。

*パート 2.* $\Delta$ の 1 つの公理 $\delta$ の証明を見てください。有限のテキストです。 $M$ では有限個の公理を使用します。それらの一部は、アトミック式の名前、値、および $\Vdash^*$ を定義する再帰を提供します。他の人は、発生する有限数の式に対して、強制法定理の密な集合を与えます。残りは上記で構築されたセットを提供します。すべての $\delta \in \Delta$ に対するこれらすべての公理を $\Lambda$ に代入します。 $\Lambda$ には再帰の公理が含まれているため、名前、値、および $M[G]$ は、$\Lambda$ の各推移モデル $M$ にとって意味があります。
:::

$M[G]$ の分離の証明は、$M$ の分離と強制法定理を使用します。置換の証明は $M$ で置換を使用し、選択の証明のみ $M$ で選択を使用します。したがって、$M$ が ZF のモデルである場合、$M[G]$ は ZF のモデルになります。

::: pitfall
パート 2 では、リスト $\Lambda$ が $\Delta$ よりも長くなります。 $M[G]$ で分離の 1 つのケースを取得するには、$\varphi$ の代わりに式「$p \Vdash^* \varphi(\bar{\tau})$」を使用して、$M$ の他のケースを使用します。したがって、「$\Delta$ のモデルには $\Delta$ のモデルである拡張機能がある」ということは、私たちが証明したものではありません。
:::

$M[G]$ で ZFC のすべての定理を使用できるようになりました。たとえば、$M[G]$ では、@ex:fnam-cohen-name の集合 $c$ には補数、特徴的な関数、および $\mathcal{P}(\omega)$ 内の場所があり、それらの名前は検索しません。

## 異なるポーズ、同じ拡張子

高密度の埋め込みは、一般的なフィルターを 1 つのポーズセットから別のポーズセットに運びます (@lem:fpos-dense-embedding)。拡張機能は同じセットになります。

::: proposition prop:fnam-dense-embedding (高密度の埋め込みと拡張)
$\mathbb{P}, \mathbb{Q} \in M$ をポーズセットの強制法とし、$i: \mathbb{P} \to \mathbb{Q}$ を $i \in M$ との密な埋め込みとします。

1. $G$ が $M$ および $H = \{q \in \mathbb{Q} : i(p) \le q \text{ for some } p \in G\}$ ではなく $\mathbb{P}$ で汎用である場合は、$M[G] = M[H]$ になります。
2. $H$ が $M$ および $G = i^{-1}[H]$ ではなく $\mathbb{Q}$ で汎用である場合は、$M[G] = M[H]$ になります。

したがって、$\mathbb{P}$ と $\mathbb{Q}$ は、$M$ の同じ汎用拡張子を持ちます。
:::

::: proof
*パート 1.* @lem:fpos-dense-embedding により、$H$ は $M$ よりも $\mathbb{Q}$ 上でジェネリックであり、$M$ を含む ZF の推移モデルには、$H$ が含まれる場合に限り、$G$ が含まれます。セット $M[G]$ は、$M \subseteq M[G]$ および $G \in M[G]$ を含む ZF の推移モデルです。したがって、$H \in M[G]$、@thm:fnam-extension のパート 4 は $M[H] \subseteq M[G]$ になります。同じく$M[G] \subseteq M[H]$。

*パート 2.* @lem:fpos-dense-embedding のパート 3 により、$G$ は汎用であり、$H$ はパート 1 が $G$ から作成したフィルターです。
:::

たとえば、ポーズセット $\mathbb{P}$ と、$M$ で計算されたそのブール補完の非ゼロ要素は、同じ汎用拡張子を持ちます。 $2^{<\omega}$ のシーケンスと $\operatorname{Fn}(\omega, 2)$ の条件も同じ拡張子を持ちます。したがって、最も扱いやすいポセットを選択します。

::: check chk:fnam-zfc
1. $\mathbb{P} = \{\mathbb{1}, a, b\}$、$\tau = \{(\emptyset, \mathbb{1}), (\check{1}, a)\}$の@eq:fnam-separationに名前$\nu$のエントリを入力し、式「$x \ne \emptyset$」を入力します。
2. 冪集合の証明で、なぜすべての名前 $\rho$ と $\mathbb{1} \Vdash \rho \subseteq \tau$ のセットを取らないのですか?
3. $y$ がプロパティに設定されているだけであるという置換の証明はどこで使用されますか?
4. $M$ は選択の余地なく ZF の推移モデルです。証明のどのステップがまだ有効であり、その結果はどうなるでしょうか?
:::
