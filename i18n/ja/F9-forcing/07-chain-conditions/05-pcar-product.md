---
title: 製品
---

第 6 章では、1 つのポーズで多くの実数が一度に追加されます。それらを次々に追加することもできます。最初に $M$ の上に汎用の実 $c_0$ を追加し、次に $M[c_0]$ の上に汎用の実 $c_1$ を追加します。これも同じですか？そして、順序は重要ですか？

::: definition def:pcar-product (ポセットの製品)
$\mathbb{P}$ と $\mathbb{Q}$ を強制法ポーズセットとします。彼らの *製品* $\mathbb{P} \times \mathbb{Q}$ は、$(p, q)$ と $p \in \mathbb{P}$ および $q \in \mathbb{Q}$ のすべてのペアのセットで、順序が付いています。
$$ (p, q) \le (p', q') \iff p \le p' \text{ and } q \le q' $$
そして最大の要素は$(\mathbb{1}, \mathbb{1})$です。プロダクトを強制法することを **プロダクト強制法** と呼びます。
:::

$(p, q)$ と $(p', q')$ の 2 つのペアは、$p$ と $p'$ に互換性があり、$q$ と $q'$ に互換性がある場合にのみ互換性があります。 $G$ が $\mathbb{P}$ のフィルターであり、$H$ が $\mathbb{Q}$ のフィルターである場合、$G \times H$ は $\mathbb{P} \times \mathbb{Q}$ のフィルターになります。製品の各フィルター$K$はこの形状となります。しましょう
$$ G = \{p : (p, \mathbb{1}) \in K\} , \qquad H = \{q : (\mathbb{1}, q) \in K\} . $$
$(p, q) \in K$ の場合、$(p, \mathbb{1})$ と $(\mathbb{1}, q)$ の方が大きいため、$p \in G$ と $q \in H$ になります。逆に、$p \in G$と$q \in H$とします。次に、$(p, \mathbb{1})$ と $(\mathbb{1}, q)$ は、$K$ に共通の拡張子を持ちます。 $(p, q)$以下なので$(p, q) \in K$。

::: theorem thm:pcar-product (積の定理)
$\mathbb{P}, \mathbb{Q} \in M$ がポーズセットを強制法するものとし、$G \subseteq \mathbb{P}$ と $H \subseteq \mathbb{Q}$ とする。

1. 以下は同等です。
- $G \times H$ は、$M$ ではなく $\mathbb{P} \times \mathbb{Q}$ では汎用です。
- $G$ は、$M$ よりも $\mathbb{P}$ でジェネリックであり、$H$ は、$M[G]$ よりも $\mathbb{Q}$ でジェネリックです。
- $H$ は、$M$ よりも $\mathbb{Q}$ でジェネリックであり、$G$ は、$M[H]$ よりも $\mathbb{P}$ でジェネリックです。
2. この場合は $M[G \times H] = M[G][H] = M[H][G]$ です。
3. この場合は $M[G] \cap M[H] = M$ です。
:::

::: proof
製品から $M[G]$ までのステップでは、密なセットの名前を使用します。帰りには、密なセットの 2 番目の座標を取得します。パート 3 では、新しい最低ランクのセットを見ていきます。

*パート 1、製品から 2 つのステップまで。* $G \times H$ を $M$ よりも汎用なものとします。次に、$G$ と $H$ はフィルターです。 $D \in M$ が $\mathbb{P}$ で密である場合、$D \times \mathbb{Q}$ は製品と $M$ で密です。したがって、$G \times H$ はこれを満たし、$G$ は $D$ を満たします。したがって、$G$ は $M$ よりも汎用的です。

$D \in M[G]$ を $\mathbb{Q}$ の密集とし、$\dot{D}$ を $D$ の名前とします。一部の $p_0 \in G$ は、$\check{\mathbb{Q}}$ に $\dot{D}$ が密になるように強制法します。 $M$ で
$$ E = \{(p, q) : p \le p_0 \text{ and } p \Vdash \check{q} \in \dot{D}\} . $$
$E$ は $(p_0, \mathbb{1})$ よりも密であると主張します。 $p_1 \le p_0$ と $q_1 \in \mathbb{Q}$ にしましょう。次に、$p_1$ は、$\dot{D}$ の一部の要素が $\check{q}_1$ よりも下になるように強制法します。 @lem:fnam-maximum と @lem:fnam-decide には、$p_2 \Vdash \check{q}_2 \in \dot{D}$ を含む $\mathbb{Q}$ の $p_2 \le p_1$ と $q_2 \le q_1$ があります。ということで$(p_2, q_2) \in E$。 @prop:fpos-dense-below には、$(p, q) \in E$ と $p \in G$ および $q \in H$ のペアがあります。次に$q \in D$。したがって、$H$ は $D$ と一致します。

*パート 1、製品までの 2 つのステップ。* $G$ を $M$ よりもジェネリックにし、$H$ を $M[G]$ よりもジェネリックとします。 $D \in M$ を $\mathbb{P} \times \mathbb{Q}$ に密にします。 $M[G]$ で
$$ D^* = \{q \in \mathbb{Q} : (p, q) \in D \text{ for some } p \in G\} . $$
$\mathbb{Q}$に濃いです。 $q_0 \in \mathbb{Q}$にしましょう。 $(p, q) \in D$と$q \le q_0$がある$p \in \mathbb{P}$のセットは$M$にあり、$\mathbb{P}$には密です。したがって、$G$ にはそのような要素 $p$ があり、$q$ は $D^*$ にあります。現在、$H$ は $q$ で $D^*$ と結合しています。 $p \in G$と$(p, q) \in D$があります。したがって、$G \times H$ は $D$ と一致します。

これは、最初の 2 つのステートメントが同等であることを証明します。マップ $(p, q) \mapsto (q, p)$ は、$M$ の $\mathbb{P} \times \mathbb{Q}$ から $\mathbb{Q} \times \mathbb{P}$ への同型写像です。したがって、1 番目と 3 番目も同等です。

*パート 2.* モデル $M[G][H]$ には $M$ と $G \times H$ が含まれているため、@thm:fnam-extension による $M[G \times H] \subseteq M[G][H]$ になります。モデル $M[G \times H]$ には $M$ と $G$ が含まれるため、$M[G]$ が含まれます。 $H$も含まれています。ということで$M[G][H] \subseteq M[G \times H]$。 $M[H][G]$ の場合も証明は同じです。

*パート 3.* $M$ にはないセットが $M[G] \cap M[H]$ にあると仮定し、$x$ を最低ランクの 1 つとします。 $x$ の要素も両方のモデルに含まれており、推移的であり、ランクが小さくなります。ということで$x \subseteq M$。 $A \in M$を、$x$のランク未満のランクの$M$のすべての集合の集合とする。続いて$x \subseteq A$。 $\sigma \in M^{\mathbb{P}}$ と $\tau \in M^{\mathbb{Q}}$ を $x = \sigma_G = \tau_H$ と組み合わせます。

$(p, \mathbb{1})$ と $(\mathbb{1}, q)$ のペアは、$\mathbb{P}$ と $\mathbb{Q}$ の名前を、同じ値を持つ製品の名前に変換します。したがって、@thm:fnam-truth には、$(p, q)$ を含む $M$ 上の汎用フィルター $G' \times H'$ ごとに $\sigma_{G'} = \tau_{H'}$ となる、$p \in G$ と $q \in H$ があります。

$p$ が各 $a \in A$ の $\check{a} \in \sigma$ を決定すると主張します。そうでない場合は、$p_1, p_2 \le p$ と $p_1 \Vdash \check{a} \in \sigma$ および $p_2 \Vdash \check{a} \notin \sigma$ があります。 $\check{a} \in \tau$を決める$q' \le q$を考えてみましょう。 $q'$ が $\check{a} \in \tau$ を強制法する場合、$G' \times H'$ を $(p_2, q') \in G' \times H'$ と総称します。次に$a \in \tau_{H'}$と$a \notin \sigma_{G'}$。これは $\sigma_{G'} = \tau_{H'}$ と矛盾します。 $q'$ が $\check{a} \notin \tau$ を強制法する場合は、同様に $(p_1, q')$ を使用します。

つまり、$x = \{a \in A : p \Vdash \check{a} \in \sigma\}$。 @thm:fnam-definability では、このセットは $M$ にあり、矛盾しています。
:::

@fig:pcar-product は定理のモデルを示します。

::: figure fig:pcar-product {fig=f9-pcar-product width=0.7}
4つのモデル。各矢印は一般的な拡張機能であり、その横にフィルターが付いています。 $M$から一番上まではどちらも同じモデルとなり、真ん中の2つのモデルは$M$のセットのみが共通です。
:::

2 番目のステップでは、「$M[G]$ を超える」という言葉が重要です。 $H$ が $M$ よりも汎用的であるだけでは十分ではありません。

::: pitfall
$G$ が $M$ 上のアトムレス ポセット $\mathbb{P}$ でジェネリックである場合、$G \times G$ は $\mathbb{P} \times \mathbb{P}$ ではジェネリックではありません。 $\mathbb{P} \times \mathbb{P}$では$\{(p, q) : p \perp q\}$の集合が密で、$G$はフィルターなので$G \times G$は満たしません。 2 段階の形式: $G$ は $M[G]$ 内にあるため、$M[G]$ (@prop:fpos-not-in-model) よりも汎用的ではありません。
:::

$M$ の上に汎用フィルター $G$ および $H$ もあり、$M$ の汎用拡張には両方が含まれません。 @exr:pcar-no-amalgam はそのうちの 2 つを構築します。

## 部分関数のポーズセットの分割

$I = I_0 \cup I_1$ を素の $I_0, I_1$ とします。マップ $p \mapsto (p \restriction I_0, p \restriction I_1)$ は同型です
$$ \operatorname{Fn}(I, J, \kappa) \cong \operatorname{Fn}(I_0, J, \kappa) \times \operatorname{Fn}(I_1, J, \kappa) . $$ {#eq:pcar-split}

::: example ex:pcar-two-cohen (2 つのコーエン レアルが 1 つに)
$I = \omega$、$I_0$ を偶数、$I_1$ を奇数とします。 $c$ を $M$ 上のコーエン実数とする: $\operatorname{Fn}(\omega, 2)$ 上の汎用フィルター $G$ の場合は $c = \bigcup G$。 $c_0(n) = c(2n)$ と $c_1(n) = c(2n + 1)$ にしましょう。たとえば、$c$ が $0, 1, 1, 0, 1, 1, 0, 0$ で始まる場合、$c_0$ は $0, 1, 1, 0$ で始まり、$c_1$ は $1, 0, 1, 0$ で始まります。

積の各半分は $\operatorname{Fn}(\omega, 2)$ と同形です。 @thm:pcar-product により、$c_0$ は $M$ に対するコーエン リアルであり、$c_1$ は $M[c_0]$ に対するコーエン リアルです。 $c_0$ が $M[c_1]$ よりもコーエン リアルであることも事実です。最後に$M[c] = M[c_0][c_1]$と$M[c_0] \cap M[c_1] = M$。

今度はこれを反対側から読んでください。コーエン リアルを追加し、次に新しいモデルに 2 番目のコーエン リアルを追加すると、1 つのコーエン リアルが両方の役割を果たします。 $M[c_0]$ の後には、必ずもう 1 つのリアルが来ます: $M \subsetneq M[c_0] \subsetneq M[c]$。
:::

同様に、$\operatorname{Fn}(\omega_2 \times \omega, 2)$ は各 $\alpha < \omega_2$ で $\alpha$ の前の行と残りの行に分割されます。したがって、$M[G]$ は $M[G_\alpha]$ の拡張であり、$G_\alpha$ は最初の $\alpha$ 行を知っており、行 $g_\alpha$ は $M[G_\alpha]$ に対するコーエン実数です。第 8 章と第 11 章では、これが何度も使用されています。 $M[G]$ のセットは、多くの場合、すでに小さなパーツのモデルに含まれており、ポーズセットの残りの部分は同じ種類のポーズセットです。

::: check chk:pcar-product
1. $\mathbb{Q}$ には要素 $\mathbb{1}$ のみを含めます。 @thm:pcar-productは何と言っていますか?
2. @ex:pcar-two-cohen では、$d(n) = c_0(n) + c_1(n)$ を $2$ で割ります。 $d \notin M[c_0]$ を表示します。
3. 2 つの $\kappa$-closed ポセットの積は $\kappa$-closed ですか?
4. $c$ をコーエン実数とし、$c'(n) = 1 - c(n)$ とします。 $c'$ は $M$ よりも本物のコーエンですか? $M[c]$の上の1つですか？
:::
