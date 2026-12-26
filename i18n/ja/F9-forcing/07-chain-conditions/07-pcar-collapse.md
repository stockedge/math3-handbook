---
title: 崩壊する枢機卿
---

これまで枢機卿を失ったのは事故だった。ここでは意図的に枢機卿を削除していますが、どれが枢機卿なのかを正確に知りたいと考えています。

## 枢機卿1名

::: definition def:pcar-collapse (λ から κ への崩壊)
$\kappa$ を通常の無限基数とし、$\lambda > \kappa$ を基数とします。 $\lambda$ および $\kappa$ の **折りたたみポーズセット** は $\operatorname{Fn}(\kappa, \lambda, \kappa)$ です。その条件は、$\kappa$ から $\lambda$ の一部の $\kappa$ 未満の要素を持つ関数です。
:::

::: proposition prop:pcar-collapse (崩壊によって取り除かれるもの)
$\kappa < \lambda$ を $M$ の無限基数とし、$\kappa$ を $M$ の正規とする。 $\rho$ を、$M$ で計算された基数 $\lambda^{<\kappa}$ とします。 $G$ を $M$ ではなく $\operatorname{Fn}(\kappa, \lambda, \kappa)^M$ でジェネリックにします。したがって、$M[G]$ の基数は、$\mu \le \kappa$ または $\mu > \rho$ を備えた $M$ の基数 $\mu$ とまったく同じになります。 $M$ の基底 $\mu < \kappa$ ごとに、モデルには $\mu$ の同じサブセットがあります。
:::

::: proof
ポセットは $\kappa$ で @lem:pcar-fn-closed によって閉じられます。したがって、@thm:pcar-closed は最後の文を与え、$\kappa$ までの枢機卿が生き残ることを示しています。

$M$ で条件をカウントします。 $\kappa$ は正規であるため、条件のドメインは一部の $\beta < \kappa$ のサブセットです。したがって、条件は最大でも $\kappa \cdot (\lambda + 1)^{<\kappa} = \rho$ です。 @prop:pcar-small までにポーズセットは $\rho^+$-cc を持ち、@thm:pcar-cc までに $\rho$ より上のすべての枢機卿が生き残ります。

$\mu < \kappa$ を $M$ の基数とし、$s: \mu \to \lambda$ を $M$ の関数とします。 $p$を条件とします。そのドメインは $\kappa$ 内でいくつかの $\gamma$ によって制限されているため、$p \cup \{(\gamma + \xi, s(\xi)) : \xi < \mu\}$ が条件となります。したがって、一般的に、すべての $\xi < \mu$ に対して $g(\gamma + \xi) = s(\xi)$ を伴う $\gamma < \kappa$ が存在し、ここで $g = \bigcup G$ になります。したがって、$M[G]$ では、順序数 $\kappa$ を、$M$ の $\mu$ から $\lambda$ までのすべての関数のセットにマッピングできます。したがって、順序数 $(\lambda^\mu)^M$ のサイズは、$M[G]$ で最大 $\kappa$ になります。順序数 $\rho$ は、$\mu < \kappa$ のこれらの順序数の上限であるため、そのサイズは最大でも $\kappa \cdot \kappa = \kappa$ です。したがって、$\kappa < \alpha \le \rho$ を持つ順序数 $\alpha$ は、$M[G]$ の基数にはなりません。
:::

したがって、$\lambda$ の崩壊により、$\lambda$、$\kappa$ と $\lambda$ の間のすべての基数、および $\lambda^{<\kappa}$ までの基数も削除されます。 $M$ で GCH が true の場合、@prop:cof-gch-powers は次のようになります。
$$ \lambda^{<\kappa} = \begin{cases} \lambda & \text{if } \operatorname{cf} \lambda \ge \kappa , \\ \lambda^+ & \text{if } \operatorname{cf} \lambda < \kappa . \end{cases} $$ {#eq:pcar-gch-collapse}

::: example ex:pcar-collapse-table (GCHのもとで3件の崩壊)
$M$ で GCH を true とします。

- $\operatorname{Fn}(\omega_1, \omega_3, \omega_1)$: ここは $\operatorname{cf} \omega_3 = \omega_3$、つまり $\rho = \omega_3$。枢機卿 $\omega_2^M$ と $\omega_3^M$ は去り、$\omega_4^M$ が新しい $\omega_2$ になります。
- $\operatorname{Fn}(\omega, \omega_\omega)$: ここでは $\kappa = \omega$ と $\rho = \omega_\omega$ です。 $\omega_n^M$ と $n \ge 1$ および $\omega_\omega^M$ はすべて可算になります。新しい$\omega_1$は$\omega_{\omega + 1}^M$です。
- $\operatorname{Fn}(\omega_1, \omega_\omega, \omega_1)$: ここは $\operatorname{cf} \omega_\omega = \omega < \omega_1$、つまり $\rho = \omega_{\omega + 1}$。この崩壊により、$\omega_\omega$ の *後継者* も削除され、新しい $\omega_2$ は $\omega_{\omega + 2}^M$ になります。その理由は、$\omega_\omega$ の各可算シーケンスは $g$ の一部として発生し、これらのシーケンスが $\aleph_{\omega + 1}$ 存在するためです。
:::

## θ 未満のすべての基数

$\kappa$ と基数 $\theta$ の間の基数をすべて折りたたんで、$\theta$ を維持することはできますか?すると、$\theta$ は $\kappa^+$ になります。 $\theta = \lambda^+$ と $\lambda^{<\kappa} = \lambda$ の場合、ポーズセット $\operatorname{Fn}(\kappa, \lambda, \kappa)$ がそれを行います。 $\theta$ が限界基数である場合、$\theta$ より下に最大の基数は存在せず、それらすべてを同時に折りたたみます。

::: definition def:pcar-levy-collapse (レヴィ崩壊)
$\kappa$ を通常の無限基数とし、$\theta > \kappa$ を順序数とします。 **Lévy の崩壊** $\operatorname{Col}(\kappa, {<}\theta)$ は、$p$ のすべての関数のセットです。
$$ \operatorname{dom}(p) \subseteq \theta \times \kappa , \qquad |p| < \kappa , \qquad p(\alpha, \xi) < \alpha \text{ for all } (\alpha, \xi) \in \operatorname{dom}(p) . $$
注文は$p \le q \iff p \supseteq q$です。
:::

条件は、$\alpha < \theta$ 列と $\kappa$ 列ごとに行を含むテーブルを記述します。行 $\alpha$ のエントリは、$\alpha$ より下の順序数です。したがって、汎用関数は行 $\alpha$ の場所を $\alpha$ にマップします。

::: theorem thm:pcar-levy-collapse (Lévy)
$\kappa$ を $M$ の通常の無限基数とし、$\theta > \kappa$ を $M$ でアクセスできないものとします。 $\mathbb{P} = \operatorname{Col}(\kappa, {<}\theta)^M$ とし、$G$ を $M$ ではなく $\mathbb{P}$ で汎用的にします。

1. $M$ では、ポセット $\mathbb{P}$ は $\kappa$-closed であり、$\theta$-cc を持ちます。
2. $M[G]$ の基数は、$\mu \le \kappa$ または $\mu \ge \theta$ を含む $M$ の基数 $\mu$ とまったく同じです。したがって、$\theta = \kappa^+$ は $M[G]$ で true になります。
:::

::: proof
*パート 1.* 私たちは $M$ で働いています。ポセットは、@lem:pcar-fn-closed の証明によって $\kappa$ で閉じられます。つまり、減少シーケンスの $\kappa$ 未満の条件の結合が条件です。

$\theta$-cc の場合、$(p_i)_{i < \theta}$ を条件のファミリーとします。枢機卿 $\theta$ は規則的で、$\kappa$ よりも大きいです。 $\alpha < \theta$ とし、$\nu < \theta$ を $|\alpha|, \kappa \le \nu$ の無限基数とします。次に、$\theta$ は強力な制限 (@def:cum-inaccessible) であるため、$|\alpha|^{<\kappa} \le \nu^\nu = 2^\nu < \theta$ になります。したがって、@thm:pcar-delta-system は、$i \in K$ を持つ $p_i$ のドメインがルート $R$ を持つΔシステムを形成するように、サイズ $\theta$ のセット $K \subseteq \theta$ を与えます。こちらは$|R| < \kappa < \theta$。したがって、すべての $(\alpha, \xi) \in R$ に対して $\alpha < \beta$ となるような順序数 $\beta < \theta$ が存在します。各 $i \in K$ について、関数 $p_i \restriction R$ の値は $\beta$ より小さくなります。このような関数は最大でも $|\beta|^{|R|} < \theta$ あります。つまり、$p_i \restriction R = p_j \restriction R$を備えた$K$には$i \ne j$があります。すると$p_i \cup p_j$が条件となり、$p_i$と$p_j$は互換性があります。

*パート 2.* パート 1 では、@thm:pcar-closed および @thm:pcar-cc、$\kappa$ までは $M$ の枢機卿であり、$\theta$ 以降は $M[G]$ の枢機卿です。 $\kappa < \alpha < \theta$にして、$g = \bigcup G$にしてみましょう。 $\eta < \alpha$ の場合、$D_\eta$ を、一部の $\xi < \kappa$ に対する $p(\alpha, \xi) = \eta$ を含む条件 $p$ のセットとします。これは $M$ にあり、各条件の行 $\alpha$ のエントリが $\kappa$ よりも少ないため、密度が高くなります。したがって、$\xi \mapsto g(\alpha, \xi)$ はそれぞれの値 $\eta < \alpha$ を取ります。したがって、$M[G]$ の $|\alpha| \le \kappa$、および $\alpha$ はそこでは枢機卿ではありません。
:::

@fig:pcar-levy-collapse は枢機卿に何が起こるかを示しています。

::: figure fig:pcar-levy-collapse {fig=f9-pcar-levy-collapse width=0.92}
$\kappa = \omega_1$ のレヴィ崩壊。上の線は $M$ の基数を示し、下の線は $M[G]$ の基数を示します。厳密に $\omega_1$ とアクセス不可能な $\theta$ の間にある基数はすべて $\omega_1$ に分類され、サイズ $\aleph_1$ の順序数になります。基本的な $\theta$ は新しい $\omega_2$ です。
:::

この証明では、$\theta$ の 2 つのプロパティを使用します。それは正規のものであり、各 $\alpha < \theta$ に対する $|\alpha|^{<\kappa} < \theta$ です。 2番目を省略することはできません。 $\lambda < \theta \le \lambda^{<\kappa}$ の場合、テーブルの行は @prop:pcar-collapse のように $\theta$ に折りたたまれます。 ZFC が一貫している場合 (@prop:gchl-inaccessible-strength)、アクセスできない基数が存在するという仮説は ZFC では証明できません。

$\kappa$ の新しいサブセットは、崩壊の小さな部分の後にすでに表示されています。 $\kappa < \alpha < \theta$ の場合は $G_\alpha = G \cap \operatorname{Col}(\kappa, {<}\alpha)$ にします。

::: lemma lem:pcar-levy-parts (κのサブセットは早期に出現する)
$\kappa$、$\theta$、および $G$ を @thm:pcar-levy-collapse と同様にし、$A \in M[G]$ を $\kappa$ のサブセットとします。次に、$\kappa < \alpha < \theta$ と $A \in M[G_\alpha]$ を備えた $\alpha$ があります。モデル $M[G]$ は、$\alpha$ 以降の行を持つポーズセットの一部による $M[G_\alpha]$ の一般的な拡張です。
:::

::: proof
$\sigma = \bigcup_{\xi < \kappa} \{\check{\xi}\} \times C_\xi$ を $A$ の素敵な名前にしましょう。 $M$ では、各アンチチェーン $C_\xi$ のサイズは $\theta$ より小さく、$\theta$ は通常です。したがって、すべての $C_\xi$ の和集合のサイズは $\theta$ より小さくなり、これらの条件で発生するすべての行のセットも同様になります。この行セットは、$\kappa < \alpha < \theta$ を持ついくつかの $\alpha$ によって境界されます。したがって、すべての $C_\xi$ は $\operatorname{Col}(\kappa, {<}\alpha)^M$ および $A = \{\xi : C_\xi \cap G_\alpha \ne \emptyset\} \in M[G_\alpha]$ のサブセットになります。 @eq:pcar-split と同様に、ポーズセットは $\alpha$ より前の行を含む部分と $\alpha$ 以降の行を含む部分の積です。 2 番目の文は @thm:pcar-product です。
:::

$M$ の $\alpha$ より前の部分のサイズは $\theta$ より小さくなります。したがって、$\theta$ は $M[G_\alpha]$ (@prop:pcar-power-bound) ではまだアクセスできず、そこの $2^\kappa < \theta$ にもアクセスできません。したがって、$M[G]$ では、セット $\mathcal{P}(\kappa)$ は、サイズが最大 $\kappa$ および $2^\kappa = \kappa^+$ の $\theta = \kappa^+$ セットの和集合です。セクション 11.8 では、$\kappa = \omega$ の補題を使用します。ここで、$\omega$ のサブセットは実数です。

## クレパの木

可算レベルを持つ高さ $\omega_1$ のツリーには、$\aleph_1$ ノードがあります。すべてのレベルで分岐をいくつ持つことができますか?

::: definition def:pcar-kurepa (クレパの木)
**クレパ ツリー**は、可算レベルと少なくとも $\aleph_2$ の最終分岐を持つ高さ $\omega_1$ のツリーです。
:::

高さ $\omega_1$ の完全なバイナリ ツリーには多くの分岐がありますが、そのレベル $\omega$ には $2^{\aleph_0}$ ノードがあります。 $\mathbf{L}$ には、@exr:gchl-kurepa のソロベイの定理によるクレパ ツリーがあります。レヴィ崩壊では、レヴィ崩壊を持たないモデルが得られます。

::: theorem thm:pcar-silver (シルバー)
$\theta$ を $M$ でアクセス不能にし、$G$ を $M$ 上の $\operatorname{Col}(\omega_1, {<}\theta)^M$ で汎用にします。すると$M[G]$にはクレパの木がありません。
:::

証明は[@silver1971a]にあります。その計画では、この章のツールを使用します。 $T \in M[G]$ を可算レベルを持つ高さ $\omega_1$ の木とする。そのノードのセットは $\omega_1$ であると仮定できます。 @lem:pcar-levy-parts によって、$T$ の順序をコード化するセットに使用され、ツリーは $M[G_\alpha]$ の中にあります。 $M$ と $M[G_\alpha]$ は $M$ の要素の同じ可算シーケンスを持つため、残りの折りたたみは $M[G_\alpha]$ で $\sigma$ で閉じられます。 $\sigma$ で閉じたポセットは、そのようなツリーに新しい cofinal ブランチを追加しません。 (@exr:pcar-suslin-branch は、ツリーに cofinal 分岐がない場合にこれを証明しており、一般的なケースも同様です。) したがって、$M[G]$ 内の $T$ の cofinal 分岐はすべて $M[G_\alpha]$ にあります。そのモデルには最大でも $2^{\aleph_1} < \theta$ があります。 $M[G]$ では、これは最大でも $\aleph_1$ です。

アクセスできない枢機卿が必要です。 Solovay は、Kurepa ツリーがない場合、$\mathbf{L}$ では $\omega_2$ にアクセスできないことを示しました ([@jech2003] を参照)。したがって、「クレパの木は存在しない」ということは、アクセスできない枢機卿が存在する場合に限り、ZFC と一致します。

::: check chk:pcar-collapse
1. $M$ で GCH を true とします。 $\operatorname{Fn}(\omega_2, \omega_{\omega_1}, \omega_2)$ が削除する枢機卿はどれですか?
2. どのポセットが $\omega_5^M$ を $M[G]$ の最初の不可算枢機卿にしますか?あらゆる種類のモデルを使用します。
3. $\operatorname{Col}(\kappa, {<}\theta)$の$0$行とは何ですか? $1$行とは何ですか?
4. $\theta$ を $M$ でアクセス不能にし、$G$ を $\operatorname{Col}(\omega, {<}\theta)^M$ で汎用にします。 $M[G]$の$\omega_1$、$\omega_2$とは何ですか？
:::
