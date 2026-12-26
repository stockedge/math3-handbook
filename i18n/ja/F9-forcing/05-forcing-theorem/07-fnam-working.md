---
title: 名前の扱い方
---

$\mathbb{P} = \operatorname{Fn}(\omega, 2)$ にしましょう。 $0 \in c$ の場合は値 $5$、$0 \notin c$ の場合は値 $7$ を持つ名前が必要です。条件 $q_0 = \{(0, 1)\}$ および $q_1 = \{(0, 0)\}$ は最大のアンチチェーンを形成するため、そのうちの 1 つが $G$ に存在します。 $\check{5}$ のすべてのエントリを $\mathbb{1}$ の代わりに $q_0$ で取得し、$\check{7}$ のすべてのエントリを $q_1$ で取得します。これは 1 つの名前であり、私たちが望むことを実現します。このセクションでは、このアイデアに基づいて、接着された名前と通常の形式の名前という 2 つのツールを作成します。

## 混合

::: lemma lem:fnam-mixing (混合)
$A \in M$ を $\mathbb{P}$ のアンチチェーンとし、$(\nu_q)_{q \in A}$ を $M^{\mathbb{P}}$ の名前の $M$ のファミリーとします。次に、各 $q \in A$ に $q \Vdash \pi = \nu_q$ を含む $\pi \in M^{\mathbb{P}}$ という名前があります。
:::

::: proof
しましょう
$$ \pi = \{(\sigma, r) : \text{there are } q \in A \text{ and } s \text{ with } r \le q,\ r \le s \text{ and } (\sigma, s) \in \nu_q\} . $$
この名前は $M$ にあります。 $q \in A$ とし、$G$ を $q \in G$ と総称します。 $\pi_G = (\nu_q)_G$を表示します。

$x \in \pi_G$ とすると、$x = \sigma_G$ と $(\sigma, r) \in \pi$ および $r \in G$ になります。定義のように $q' \in A$ と $s$ を考えます。 $r \le q'$ 以来、$q' \in G$ も。 1 つのフィルター内の $A$ の 2 つのメンバーは等しいため、$q' = q$ となります。 $r \le s$ から $s \in G$ が得られます。ということで$\sigma_G \in (\nu_q)_G$。逆に、$(\sigma, s) \in \nu_q$を$s \in G$とします。フィルターには、$q$ および $s$ の共通拡張子 $r$ が含まれています。続いて$(\sigma, r) \in \pi$、$\sigma_G \in \pi_G$。
:::

@fig:fnam-mixing に画像が表示されます。 $A$ のメンバーの下のポーズセットの部分は一致していないため、各部分で別の名前を選択できます。

::: figure fig:fnam-mixing {fig=f9-fnam-mixing width=0.82}
アンチチェーン $\{q_0, q_1, q_2\}$ をミキシングします。 $q_i$ の下では、名前 $\pi$ は $\nu_{q_i}$ として動作します。汎用フィルターには最大 1 つの $q_i$ が含まれ、$\pi$ の値は $\nu_{q_i}$ になります。
:::

## 最大限の原則

$p \Vdash \exists x\, \varphi(x)$ の場合、$M[G]$ と $p \in G$ のそれぞれの拡張子に証人が存在します。異なるフィルターには異なる証人が必要になる可能性があり、@cor:fnam-rules のルールは、高密度の条件セットに対してのみ名前を与えます。ミキシングすると、すべてに対して 1 つの名前が得られます。これが**強制法の最大原理**です。

::: lemma lem:fnam-maximum (最大原理)
$p \in \mathbb{P}$、$\varphi(x, \bar{y})$ を式、$\bar{\tau}$ を $M^{\mathbb{P}}$ の名前とします。 $p \Vdash \exists x\, \varphi(x, \bar{\tau})$ の場合、$p \Vdash \varphi(\pi, \bar{\tau})$ を含む $\pi \in M^{\mathbb{P}}$ という名前があります。
:::

::: proof
私たちは$M$で働いています。 @thm:fnam-definability によるセット
$$ E = \{q \le p : q \Vdash \varphi(\nu, \bar{\tau}) \text{ for some name } \nu\} $$
$M$にあります。 @cor:fnam-rules では、$p$ よりも下に密度が高くなります。 $M$ の Zorn の補題 (@thm:cho-zorn) により、$E$ に含まれるアンチチェーンの中で最大のアンチチェーン $A \subseteq E$ が存在します。 $q \in A$ ごとに、$\nu_q$ と $q \Vdash \varphi(\nu_q, \bar{\tau})$ という名前を選択します。そのような名前には適切なクラスが存在する可能性があります。したがって、最初に $q \in A$ ごとに 1 つを含む名前のセットを置換して取得し、次に $M$ で選択を使用します。 $A$ および $(\nu_q)_{q \in A}$ の @lem:fnam-mixing の名前を $\pi$ とします。

$G$ を $p \in G$ と総称します。私たちは$G \cap A \ne \emptyset$と主張します。セット $A$ は $p$ の下に優先されます。$q \le p$ の場合、一部の $e \le q$ は $E$ 内にあります。最大の理由により、$e$ は $A$ のメンバーと互換性があるか、または $A$ のメンバーです。したがって、$q$ は $A$ のメンバーと互換性があります。したがって、$q \in G$ は $A$ のすべてのメンバーと互換性がありません。$G$ 内の $q$ および $p$ の共通拡張も互換性があります。 @prop:fpos-dense-below のパート 2 により、フィルター $G$ は $A$ と一致します。 $q \in G \cap A$を見てください。次に、$\pi_G = (\nu_q)_G$、$M[G]$ では $\varphi((\nu_q)_G, \bar{\tau}_G)$ が true になります。したがって、$\varphi(\pi_G, \bar{\tau}_G)$ は $M[G]$ で true になります。
:::

証明では $M$ の選択を 2 回使用します。これは偶然ではありません。@exr:fnam-maximum-choice は原則から選択の形式を取り戻します。

## 条件が値を決定する

$\tau$ を名前とし、$A \in M$ を $p \Vdash \tau \in \check{A}$ とする。 $p \in G$ の各拡張では、値 $\tau_G$ は $A$ の要素です。つまり古いセットですが、どれがどれになるかは$G$次第です。

::: lemma lem:fnam-decide (値を決める)
$A \in M$、$\tau \in M^{\mathbb{P}}$、$p \Vdash \tau \in \check{A}$ とします。

1. セット $\{q \le p : q \Vdash \tau = \check{x} \text{ for some } x \in A\}$ は $M$ 内にあり、$p$ の下に密集しています。
2. $q \Vdash \tau = \check{x}$ および $r \Vdash \tau = \check{y}$ と $x \ne y$ の場合は、$q \perp r$。
:::

::: proof
*パート 1.* このセットは、@thm:fnam-definability の $M$ にあります。 $s \le p$ とし、$G$ を $s \in G$ と総称します。続いて$\tau_G \in A$。 $x = \tau_G$にしましょう。 @thm:fnam-truth によって、一部の $t \in G$ は $\tau = \check{x}$ を強制法します。 $s$と$t$の共通拡張子$q$がセットになっています。

*パート 2.* 一般的な拡張機能では $\check{x} = \check{y}$ が強制法されますが、これはどの拡張機能でも false です。
:::

したがって、$M$ の人は、$p$ の下に $\tau$ の *可能な値* をすべてリストすることができます。これらは、一部の $q \le p$ が $\tau = \check{x}$ を強制法する $x \in A$ です。異なる可能な値は、互換性のない条件に属します。 $\mathbb{P}$ のすべてのアンチチェーンが小さい場合、可能な値はほとんどありません。この発言がセクション 6.3 の始まりです。

::: example ex:fnam-decide (新しいセットの最小要素)
$\operatorname{Fn}(\omega, 2)$ では、$\dot{m}$ を $\mathbb{1} \Vdash$ を持つ名前にします。「$\dot{m}$ は $\dot{c}$ の最小要素です」。 $\mathbb{1}$ は $\dot{c} \ne \emptyset$ を強制法するため、最大原理によって存在します。条件 $p = \{(0, 0), (2, 1)\}$ は $\dot{m}$ を決定しません。可能な値は 2 つあります。$p \cup \{(1, 1)\}$ は $\dot{m} = \check{1}$ を強制法し、$p \cup \{(1, 0)\}$ は $\dot{m} = \check{2}$ を強制法します。 $p$ がない場合、各 $n \in \omega$ が可能な値です。
:::

## 素敵な名前

異なる名前は同じ値を持つことができ、$M^{\mathbb{P}}$ は $M$ の適切なクラスです。したがって、すべての名前を数えることによって、$M[G]$ 内の $\omega$ のサブセットを数えることはできません。十分に小さく、すべてのサブセットを提供できる名前のセットが必要です。

::: definition def:fnam-nice-name (素敵な名前)
$A \in M$ にしましょう。 $A$ のサブセットの **素敵な名前** は、次の形式の名前 $\nu \in M^{\mathbb{P}}$ です。
$$ \nu = \bigcup_{x \in A} \{\check{x}\} \times C_x , $$ {#eq:fnam-nice-name}
ここで、各 $C_x$ は $\mathbb{P}$ のアンチチェーンです。空のアンチチェーンは許可されます。
:::

適切な名前には、@fig:fnam-nice-name のように、$A$ の要素ごとに 1 つのアンチチェーンがあります。要素 $x$ は、$G$ が $C_x$ を満たす場合に限り、$\nu_G$ に含まれます。 $C_n = \{\{(n, 1)\}\}$と合わせて@ex:fnam-cohen-nameの$\dot{c}$という名前もいいですね。

::: figure fig:fnam-nice-name {fig=f9-fnam-nice-name width=0.9}
$\omega$ のサブセットの素敵な名前: 番号 $n$ ごとに 1 つのアンチチェーン $C_n$。色付きのパスは、有限シーケンスのポーズセット内の汎用フィルターです。 $C_0$ および $C_2$ を満たすため、$0$ および $2$ は値に含まれますが、$1$ は含まれません。
:::

::: proposition prop:fnam-nice-names (素敵な名前だけで十分です)
$A \in M$ と $\tau \in M^{\mathbb{P}}$ とします。 $A$ のサブセットには $\nu \in M^{\mathbb{P}}$ という素敵な名前があり、$M$ 上の $\mathbb{P}$ 上の各汎用フィルター $G$ に $\nu_G = \tau_G \cap A$ が付けられます。特に、$M[G]$ の $A$ の各サブセットは、素敵な名前の値です。
:::

::: proof
$M$ では、$x \in A$ ごとに、$E_x = \{p \in \mathbb{P} : p \Vdash \check{x} \in \tau\}$ に含まれるアンチチェーンの中で最大のアンチチェーン $C_x$ を選択します。 $E_x$ のセットは、$M$ と @thm:fnam-definability でファミリーを形成するため、$M$ の選択で十分です。これらのアンチチェーンの素敵な名前を $\nu$ にしましょう。

$G$ を汎用とします。 $x \in \nu_G$ の場合、$G$ は $C_x \subseteq E_x$ を満たすため、$x \in \tau_G$ になります。 $x \in A$も。では、$x \in \tau_G \cap A$ にしましょう。 @thm:fnam-truthには$p \in G \cap E_x$があります。 $G$ が $C_x$ を満たさないとします。 @prop:fpos-dense-below のパート 2 には、$C_x$ のすべてのメンバーと互換性のない $q \in G$ があります。 $r \in G$ を $p$ と $q$ の共通拡張子とします。次に、$r \in E_x$、および $r$ は、$C_x$ のすべてのメンバーと互換性がありません。したがって、$C_x \cup \{r\}$ は $E_x$ のより大きなアンチチェーンです。これは矛盾です。したがって、$G$ は $C_x$、および $x \in \nu_G$ と一致します。

$B \in M[G]$ と $B \subseteq A$ の場合は、$\tau_G = B$ を使用して $\tau$ という名前を付けます。
:::

順序に注意してください。素敵な名前は、$G$ ではなく、$\tau$ に依存します。

::: example ex:fnam-count (1 つの新しいレアルは何レアル追加されますか?)
$\mathbb{P} = \operatorname{Fn}(\omega, 2)$ にしましょう。ポセットは $M$ で数えられます。したがって、$M$ には最大でも $(2^{\aleph_0})^M$ のアンチチェーンがあり、最大でも
$$ \bigl( (2^{\aleph_0})^{\aleph_0} \bigr)^M = (2^{\aleph_0})^M $$
$\omega$ のサブセットに素敵な名前を付けました。素敵な名前からその値へのマップは $M[G]$ にあり、命題によれば $\mathcal{P}(\omega) \cap M[G]$ になります。したがって、$M[G]$ には、順序数の $(2^{\aleph_0})^M$ が持つ要素と同じ数の $\omega$ のサブセットが含まれます。特に、$M$ で CH が真である場合、$M[G]$ でも真です。$\omega_1^M$ から $\mathcal{P}(\omega)$ へのマップは、$M[G]$ の連続体が最大でも $\aleph_1$ であることを示しています。
:::

したがって、$\operatorname{Fn}(\omega, 2)$ で強制法しても CH は破壊されません。第 6 章では多くの実数が追加されます。

::: check chk:fnam-working
1. $\operatorname{Fn}(\omega, 2)$ にはこのセクションの最初に説明した名前を記述し、$5$ と $7$ の代わりに値 $1$ と $2$ を記述します。
2. $G$ が $A$ を満たさない場合、@lem:fnam-mixing の証明における名前 $\pi$ の値は何ですか?
3. $\mathbb{P} = \{\mathbb{1}, a, b\}$ の場合、アンチチェーンをリストします。 $\{0\}$ のサブセットにふさわしい名前はいくつありますか?
4. $\{(\check{0}, \{(0, 1)\}), (\check{0}, \{(1, 1)\})\}$ は $\operatorname{Fn}(\omega, 2)$ の良い名前ですか?同じ値を持つ素敵な名前を見つけてください。
:::
