---
title: 適切な強制力
---

ccc を持つポーズセットは $\omega_1$ を保持し、$\sigma$ で閉じたポーズセットも同様です。 2 つの証明は見た目が異なります。1 つはアンチチェーンをカウントし、もう 1 つは下限を取得します。 Shelah は両方を含む 1 つのプロパティを見つけました。これにより、$\omega_1$ が生き残る理由が説明されています。可算基本サブモデルを通してポーズセットを調べます。

このセクションでは ZFC で作業し、$M$ に対して汎用フィルターを適用するときに $M$ 内の定義を読み取ります。 @sec:absm-axioms から、$H(\theta)$ は $\theta$ 未満の遺伝サイズのすべてのセットのセットであることを思い出してください。可算 $X \preccurlyeq H(\theta)$ の場合、@prop:absm-submodels を使用します。$X$ の可算要素である $\omega \subseteq X$ は、$X$ のサブセットであり、$\delta_X = X \cap \omega_1$ は可算極限順順序数です。 $X$ の要素から $H(\theta)$ で定義できる各セットは、$X$ にあります。

## マスター条件

$\mathbb{P} \in X$ にしましょう。 $M$ 上の汎用フィルター $G$ は、各密集合 $D \in X$ と一致します。しかし、それは $X$ の *内側* $D$ に適合しますか? 「はい」の場合、$X$ の質問の答えは $X$ にあります。

::: definition def:pcar-proper (適切な強制力)
$\mathbb{P}$ を強制法ポーズセットとし、$\theta$ を $\mathcal{P}(\mathbb{P}) \in H(\theta)$ を持つ通常の不可算基数とし、$X \preccurlyeq H(\theta)$ を $\mathbb{P} \in X$ を持つ可算基数とします。

1. 条件 $q \in \mathbb{P}$ は、$\mathbb{P}$ の各密集合 $D \in X$ および各 $r \le q$ に対して、$r$ と互換性のある $d \in D \cap X$ が存在する場合、$X$ の *マスター条件* になります。 $D \cap X$ は $q$ より *下にある* と言います。
2. このようなすべての $\theta$ および $X$ について、各 $p \in \mathbb{P} \cap X$ に $X$ のマスター条件である拡張子 $q \le p$ がある場合、$\mathbb{P}$ は *適切* です。このようなポーズで強制法することを **適切な強制法**と呼びます。
:::

条件 $q$ は $X$ にある必要はありません。 $q$ を $X$ のマスター条件とし、$D \in X$ を密とし、$G$ を $q \in G$ とのジェネリック条件とします。 $D \cap X$ の一部の要素の下にある条件のセットは、$q$ の下に密集しています。したがって、$G$ はこれを満たし、$G$ は上向きに閉じているため、$G$ は $D \cap X$ を満たします。 @fig:pcar-master がこれを示しています。

::: figure fig:pcar-master {fig=f9-pcar-master width=0.9}
可算サブモデル $X$ とポセット $\mathbb{P} \in X$。バンドは密集合 $D_0, D_1, D_2 \in X$ で、その中のドットは $D_n \cap X$ の要素です。マスター条件 $q$ は $p \in X$ を下回り、$X$ の外側にあります。 $q$の各拡張子$r$は各バンドのドットと互換性があります。
:::

::: lemma lem:pcar-theta (θの選択)
$\theta_0$ を $\mathcal{P}(\mathbb{P}) \in H(\theta_0)$ を持つ最小の正則不可算基数とします。 @def:pcar-proper のパート 2 の条件が $\theta_0$ とすべての $X \preccurlyeq H(\theta_0)$ に当てはまる場合、$\mathbb{P}$ は適切です。
:::

::: proof
$\theta > \theta_0$ とし、$X \preccurlyeq H(\theta)$ を $\mathbb{P} \in X$ で数えられるようにします。 $H(\theta)$ には $\theta$ より下の順序数間の関数がすべて含まれているため、基数 $\theta_0$ は $\mathbb{P}$ から $H(\theta)$ で定義できます。したがって、$H(\theta_0)$ は、パラメータ $\mathbb{P}$ を使用して定義されている $H(\theta)$ のサブセットです。 $X_0 = X \cap H(\theta_0)$にしましょう。 $X_0 \preccurlyeq H(\theta_0)$を@thm:lsk-tarski-vaughtと示します。 $H(\theta_0)$ で $\exists x\, \varphi(x, \bar{a})$ が真で、$X_0$ で $\bar{a}$ が真である場合、$H(\theta)$ は「$H(\theta_0)$ で $\varphi(x, \bar{a})$ が真となるような $x \in H(\theta_0)$ が存在する」を満たします。 $X \preccurlyeq H(\theta)$ 以降、そのような $x$ は $X$ にあり、$X_0$ にもあります。

$\mathbb{P}$ の各サブセットは $H(\theta_0)$ にあります。したがって、$X$ と $X_0$ には、同じ密集合と $\mathbb{P}$ の同じ条件が含まれます。したがって、それらは同じマスター条件を持ちます。
:::

定義はすべての $\theta$ について語っています。したがって、適切なポーズセットを使用する証明は、$H(\theta)$ に必要なすべてのセットが含まれるような $\theta$ を取ることができます。補助定理は別の方向にも役立ちます。ポセットが適切であることを証明するには、$\theta_0$ を調べるだけで十分です。

## 定理

::: theorem thm:pcar-proper (適切なポーズセット)
1. ccc が付いた各ポーズセットは適切であり、$\sigma$ で閉じられた各ポーズセットも適切です。
2. $\mathbb{P} \in M$ を $M$ で適切なものとし、$G$ を $M$ 上の $\mathbb{P}$ で汎用とし、$A \in M$ とし、$f \in M[G]$ を $\omega$ から $A$ までの関数とします。次に、$f$ のすべての値を含む、$M$ で数えられるセット $Y \in M$ があります。特に$\omega_1^{M[G]} = \omega_1^M$。
3. $\mathbb{P} \in M$ を $M$ 内で適切なものとし、$G$ を $M$ 上の $\mathbb{P}$ 上で汎用とし、$S \in M$ を $M$ 内の $\omega_1$ の定常サブセットとする。すると、$M[G]$では$S$が$\omega_1$で静止します。
:::

::: proof
パート 2 と 3 では、可算 $X$ のマスター条件により、$G$ が $X$ 内で必要な密集合を満たすことが強制法されます。

*パート 1、ccc。* $X \preccurlyeq H(\theta)$ を定義どおりとし、$D \in X$ を密とします。 @lem:fpos-maximal-antichain によって、$\mathbb{P}$ の最大アンチチェーン $A \subseteq D$ が存在します。セット $A$ は $H(\theta)$ 内にあり、「$A \subseteq D$ は $\mathbb{P}$ の最大アンチチェーンである」は $H(\theta)$ 内でも同じことを意味します。 $X \preccurlyeq H(\theta)$なので、$X$には$A$というものがあります。可算なので、$A \subseteq X$。各条件は $A \subseteq D \cap X$ の要素と互換性があります。したがって、*各* 条件は $X$ のマスター条件です。

*パート 1、閉じたポーズセット。* $\mathbb{P}$ を $\sigma$ で閉じたものとし、$p \in \mathbb{P} \cap X$ とします。セット $X$ は可算です。 $D_0, D_1, \dots$ を、$X$ 内の $\mathbb{P}$ のすべての密集合のリストとする。 $p_0 = p$にしましょう。 $p_n \in X$ が指定された場合、$d \le p_n$ を含む $d \in D_n$ が存在します。 $X \preccurlyeq H(\theta)$ なので、$X$ にも 1 つあり、それを $p_{n + 1}$ と呼びます。 $q$ をシーケンス $(p_n)$ の下限とします。続いて$q \le p$。 $r \le q$ の場合、$n$ ごとに $r \le p_{n + 1} \in D_n \cap X$。したがって、$q$ はマスター条件です。

*パート 2.* $\dot{f}$ を $f$ の名前にし、$p_0 \in G$ で $\dot{f}$ が $\check{\omega}$ から $\check{A}$ までの関数であることを強制法します。次のプロパティを持つ条件のセット $q$ が $p_0$ よりも密であることを示します。すべての $n$ に対して $q \Vdash \dot{f}(\check{n}) \in \check{Y}$ を持つ、$M$ で可算可能なセット $Y \in M$ があります。次に、$G$ にそのような $q$ が含まれ、完了です。

$p \le p_0$ にしましょう。私たちは$M$で働いています。しましょう
$$ E = \{(r, n, a) : r \le p, \ n \in \omega, \ a \in A, \ r \Vdash \dot{f}(\check{n}) = \check{a}\} . $$
@thm:fnam-definability により、これは $M$ のセットです。 $\mathcal{P}(\mathbb{P})$ と $E$ が $H(\theta)$ に収まるほど大きい $\theta$ をとり、$\mathbb{P}, p, E \in X$ (@thm:lsk-downward) で可算な $X \preccurlyeq H(\theta)$ をとります。 $q \le p$ を $X$ のマスター条件とし、$Y = X \cap A$ とします。

$G'$ を $M$ と $q \in G'$ の総称とし、$n \in \omega$ とします。セット
$$ D_n = \{r \in \mathbb{P} : r \perp p, \text{ or } (r, n, a) \in E \text{ for some } a\} $$
@lem:fnam-decideによって密集しています。 $\mathbb{P}$、$p$、$E$、$n$から定義されているため、$X$になります。 $q$ はマスター条件なので、$r \in G' \cap D_n \cap X$ があります。また、$p \in G'$ であるため、$r$ は $p$ と互換性があり、一部の $a$ については $(r, n, a) \in E$ と互換性があります。この$a$は一意なので、$E$、$r$、$n$から$H(\theta)$に定義されており、$X$にあります。つまり$\dot{f}_{G'}(n) = a \in Y$。これは主張を証明します。

最後の文は $A = \omega_1^M$ とします。 $f$ の値は、$M$ で数えられるセット内にあります。したがって、$f$ は $\omega_1^M$ 上にはなく、$\omega_1^M$ は $M[G]$ では数えられません。

*パート 3.* $\dot{C}$ を名前とし、$p_0 \in G$ で $\dot{C}$ が $\check{\omega}_1$ のクラブであることを強制法します。 $\dot{C} \cap \check{S} \ne \emptyset$ を強制法する一連の条件が $p_0$ よりも密であることを示します。 $p \le p_0$にしましょう。 $M$ で
$$ E = \{(r, \beta, \gamma) : r \le p, \ \beta < \gamma < \omega_1, \ r \Vdash \check{\gamma} \in \dot{C}\} . $$
$\theta$ を大きく取ってください。 @prop:absm-submodels のパート 3 により、$\mathbb{P}, p, E \in X$ と可算 $X \preccurlyeq H(\theta)$ 用の $\delta_X$ のセットにはクラブが含まれます。 $S$は$M$では静止しているので、$\delta = \delta_X \in S$ではそのような$X$があります。 $q \le p$ を $X$ のマスター条件とします。 $q \Vdash \check{\delta} \in \dot{C}$ であると主張します。

$G'$ を $q \in G'$ と総称し、$\beta < \delta$ とするので、$\beta \in X$ とします。一部の $\gamma$ に対する $r$ と $r \perp p$ または $(r, \beta, \gamma) \in E$ のセットは、$p$ によって $\dot{C}$ が無制限になるように強制法されるため、密になります。 $X$にあります。したがって、以前と同様に、$r \in G' \cap X$ および $\gamma$ と $(r, \beta, \gamma) \in E$ があります。 $X \preccurlyeq H(\theta)$ と $r, \beta, E \in X$ なので、$\gamma \in X$ を取ることができます。次に$\beta < \gamma < \delta$、$\gamma \in \dot{C}_{G'}$。したがって、$\dot{C}_{G'} \cap \delta$ は、極限順序 $\delta$ 内で無制限です。 $\dot{C}_{G'}$が閉店なので$\delta \in \dot{C}_{G'}$。
:::

パート 3 の証明では、$X$ の使用法がよくわかります。 $X$ のモストウスキー崩壊では、$\delta$ が $\omega_1$ となります。マスター条件は、$X$ が $\dot{C}$ を十分に参照できるようにするため、$\delta$ がその制限になります。

::: remark rem:pcar-beyond-omega-one (ω₁を超えて)
$\sigma$ で閉じられたポーズセットの @ex:pcar-lost が示すように、適切なポーズセットは $\omega_2$ を折りたたむことができます。なので適正は$\omega_1$くらいです。その主な用途は、連続して何度も力を加える長い構造物です。 Shelah は、可算サポートを使用したそのような反復が適切性 [@shelah1998] を維持することを証明しました。第 9 章では、適切な強制法公理を使ってこれに戻ります。
:::

## 固定セット内のクラブ

固定セットの部分には代償があります。適切なポセットは、$M$ の固定セットを非固定にすることはできません。いくつかの便利なポーズセットはこれを行います。これらは適切ではありませんが、それでも $\omega_1$ を保存できます。

$S \subseteq \omega_1$ を静止させます。クラブ $C \subseteq S$ を追加できますか? $S$ に $M$ のクラブが含まれている場合は、何もする必要はありません。 @thm:club-ulam の後のテキストによると、$\omega_1$ のペアごとに素な定常サブセットが $\aleph_1$ あります。それぞれの補数には別の補数が含まれるため、これも定常です。したがって、クラブを含まない固定セット $S$ があります。 $C$の小片で強制法します。 $\mathbb{C}_S$ を、$\emptyset$ とともに最大の要素を持つすべての可算閉集合 $c \subseteq S$ の集合とする。ここで閉じているとは、$c$ の各限界点が $c$ 内にあることを意味します。 $c$ が $d$ の最初の部分、つまり $c \subseteq d$ であり、$d \setminus c$ のすべての要素が $c$ のすべての要素より大きい場合、順序は *拡張終了*: $d \le c$ です。

::: theorem thm:pcar-club-shooting (バウムガルトナー、ハリントン、クラインバーグ)
$S \in M$ を $M$ 内の $\omega_1$ の定常サブセットとし、$G$ を $M$ 上の $\mathbb{C}_S^M$ 上の汎用とする。 $C = \bigcup G$にしましょう。

1. $\omega$ から $M[G]$ の $M$ までの各機能は $M$ にあります。したがって、$\omega_1^{M[G]} = \omega_1^M$、新しいリアルはありません。
2. $C$ は、$\omega_1$ および $C \subseteq S$ のクラブです。
3. $M$ で $\omega_1 \setminus S$ が静止している場合、$M[G]$ では静止しておらず、$M$ では $\mathbb{C}_S$ は適切ではありません。
:::

::: proof
パート 1 では、$\delta_X$ が $S$ 内にある可算 $X$ 内にシーケンスを構築し、それを $\delta_X$ で閉じます。

$\beta < \omega_1$ の場合は $E_\beta = \{c \in \mathbb{C}_S : \max c > \beta\}$ とします。開いています。条件 $\emptyset$ には最大値がなく、$E_\beta$ にはありません。 $S$ には制限がないため、これは密です。指定された $c$ に対して、$s > \beta$ および $s > \max c$ を含む $s \in S$ を取得します。次に、$c \cup \{s\}$ は $E_\beta$ の条件であり、$c$ の末尾拡張です。

*パート 1.* $M$ では、$\mathbb{C}_S$ が $\omega_1$ 分散型であることを示し、@prop:pcar-distributive を使用します。 $D_0, D_1, \dots$ を開いた密集合とし、$p$ を条件とします。 @prop:absm-submodels により、$S$ は静止しているため、$S, \mathbb{C}_S, p, (D_n)_{n \in \omega} \in X$ と $\delta = \delta_X \in S$ を含む、大きな $\theta$ に対して可算 $X \preccurlyeq H(\theta)$ が存在します。最高値 $\delta$ を持つ順序数 $\beta_0 < \beta_1 < \dots$ を選択します。 $X$にあります。

$p_0 = p$ にしましょう。 $p_n \in X$ が与えられると、両方のセットがオープンで密であるため、$D_n \cap E_{\beta_n}$ 内に $p_{n + 1} \le p_n$ が存在します。 $X \preccurlyeq H(\theta)$ により、$X$ で取得できます。次に、$\max p_{n + 1} \in X \cap \omega_1 = \delta$、つまり $\beta_n < \max p_{n + 1} < \delta$ です。しましょう
$$ q = \bigcup_{n \in \omega} p_n \cup \{\delta\} . $$
これは、$\delta \in S$ 以降の $S$ の可算サブセットです。その最大の要素は $\delta$ です。閉じています: $\gamma < \delta$ を $q$ の限界点とします。 $\max p_n > \gamma$を備えた$n$があります。後のセットは $p_n$ の末尾拡張であるため、$\gamma$ より下の $q$ のすべての要素は $p_n$ にあります。ということで$\gamma \in p_n$。したがって、$q$ は条件であり、$n$ ごとに $q \le p_n$ が条件となります。したがって、$n$、および $q \le p$ ごとに $q \in D_n$ になります。

*パート 2.* 各 $c \in G$ は $S$ のサブセットであるため、$C \subseteq S$ になります。 $E_\beta$ の密度により、$\omega_1$ ではセット $C$ は無制限になります。 $G$ の 2 つの要素には共通の末尾拡張子があるため、一方は他方の最初の部分になります。したがって、空ではない $c \in G$ ごとに $C \cap (\max c + 1) = c$ になります。 $\gamma < \omega_1$を$C$の限界点とする。 $c \in G$ と $\max c > \gamma$ を組み合わせてください。すると、$\gamma$は$c$の限界点なので、$\gamma \in c \subseteq C$となります。

*パート 3.* $M[G]$ では、セット $\omega_1 \setminus S$ はクラブ $C$ と一致しません。したがって、静止しているわけではありません。 $M$ で $\mathbb{C}_S$ が適切である場合、これは @thm:pcar-proper のパート 3 と矛盾します。
:::

@fig:pcar-club はパート 1 のシーケンスを示します。

::: figure fig:pcar-club {fig=f9-pcar-club width=0.92}
回線 $\omega_1$ 上の $\mathbb{C}_S$ の条件。上段のマークは$S$を示します。各条件は $S$ の閉じた可算点の集合であり、次の条件はその最後にのみ点を追加します。シーケンスの和集合は $\delta$ を上限とします。 $\delta$ は $S$ 内にあるため、$\delta$ を追加することで閉じることができます。
:::

$\omega_1 \setminus S$ が静止している場合、ポセット $\mathbb{C}_S$ は $\sigma$ クローズではありません。最大値が点 $\delta \notin S$ に収束するシーケンスには下限がありません。このようなことが起こらないように、証明では慎重に順序を選択します。したがって、$\mathbb{C}_S$ は、分配的で閉じられていないポセットの例です。

::: check chk:pcar-proper
1. $\mathbb{P}$ を可算とし、$X$ を @def:pcar-proper のようにします。なぜ$\mathbb{P} \subseteq X$なのか？どの条件がマスター条件ですか?
2. $p$ を $X$ の要素とし、$\mathbb{P}$ をアトムレスで $\sigma$ 閉じたものとします。 $p$ は $X$ のマスター条件ですか?
3. @thm:pcar-club-shooting の証明は、$S$ が無限であるだけでなく静止していることをどこで使用していますか?
4. $S$ を $\omega_1$ より下の極限順序数のセットとする。 $\mathbb{C}_S$は妥当でしょうか？
:::
