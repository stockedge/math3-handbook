---
title: 教授
---

集合$A$から集合$B$への関係は真理値表であり、関係を構成することができます。 $A$ と $B$ がカテゴリであり、エントリがセットである場合、何が得られるでしょうか?

## 中盤までの構成

::: definition def:cody-profunctor (教授)
$\mathcal{A}$ と $\mathcal{B}$ をカテゴリとします。 $\mathcal{A}$ から $\mathcal{B}$ への **プロ関手** $P$ は関手 $P \colon \mathcal{B}^{\mathrm{op}} \times \mathcal{A} \to \mathsf{Set}$ です。遠関子の射は自然な変換です。 $Q$ を $\mathcal{B}$ から $\mathcal{C}$ までの識別子とし、$\mathcal{B}$ を小さいものとします。複合 $Q \circ P$ は、$\mathcal{A}$ から $\mathcal{C}$ までの識別子です。
$$ (Q \circ P)(c, a) = \int^b Q(c, b) \times P(b, a) . $$ {#eq:cody-profunctor}
局所的に小さい $\mathcal{A}$ の場合、$\mathcal{A}$ から $\mathcal{A}$ までの代表値 $H_{\mathcal{A}}(a', a) = \mathcal{A}(a', a)$ が単位です。
:::

$p \in P(b, a)$ は、$b$ から $a$ への矢印と考えてください。 $g \colon b' \to b$ および $f \colon a \to a'$ には、$p g \in P(b', a)$ および $f p \in P(b, a')$ があります。複合体には、要素 $q \otimes p$、$b$ で交わる 2 つの矢印 $q \in Q(c, b)$ および $p \in P(b, a)$ があります。ルールは
$$ g q \otimes p = q \otimes p g \qquad \text{for } g \colon b \to b' , \; q \in Q(c, b) , \; p \in P(b', a) . $$ {#eq:cody-profunctor-rule}
したがって、中央の $\mathcal{B}$ の射はどちらの側にも行くことができます (@fig:cody-profunctor)。集合の大きな族の余端が集合である必要はないため、中間のカテゴリは小さくなければなりません。

::: figure fig:cody-profunctor {fig=f14-cody-profunctor width=0.9}
2 つの代点の構成。射 $g \colon b \to b'$ は、$q$ と $p$ を接続します。 $b$ を通過するウェイと $b'$ を通過するウェイは、コンポジットの同じ要素です。
:::

::: example ex:cody-relations (関係と行列)
$A = \{1, 2\}$、$B = \{u, v, w\}$、および $C = \{x, y\}$ を集合とし、恒等射のみを持つ圏として見ます。 $P$ と $Q$ のセットに次のサイズを持たせます
$$ P = \begin{pmatrix} 1 & 0 \\ 1 & 1 \\ 0 & 1 \end{pmatrix} \begin{matrix} u \\ v \\ w \end{matrix} \, , \qquad Q = \begin{pmatrix} 1 & 1 & 0 \\ 0 & 0 & 1 \end{pmatrix} \begin{matrix} x \\ y \end{matrix} \, , $$
ここで、$P$ には列 $1, 2$ があり、$Q$ には列 $u, v, w$ があります。中間カテゴリには結合する射がありません。そのため、@eq:cody-profunctor は $b$ に対する素結合であり、サイズは行列として乗算されます。製品 $Q P$ には、$2, 1$ および $0, 1$ の行があります。エントリ $2$ は、$x$ から $1$、$u$、$v$ までの経路をカウントします。

関係は、方法があるかどうかだけを知っています。集合の真理値、積の「and」、余積の「or」を使用すると、余剰は $\bigvee_b ( Q(c, b) \wedge P(b, a) )$ となり、通常の関係の複合になります。ここには、$1, 1$ と $0, 1$ の行があります。
:::

Bimodules は追加バージョンです。リング $R$ および $S$ では、1 つのオブジェクトを持つカテゴリとして見られ、$R$ から $S$ への加法代接子は、左から $R$、右から $S$ の可換アクションを持つグループです。組成は、中央のリング上のテンソル積です。

::: proposition prop:cody-composition (代助詞の構成)
$\mathcal{A}$、$\mathcal{B}$、$\mathcal{C}$、$\mathcal{D}$ を小さくし、$P$、$Q$、$R$ を $\mathcal{A}$ から $\mathcal{B}$、$\mathcal{B}$ から $\mathcal{C}$、$\mathcal{C}$ から$\mathcal{D}$。ルール $(r \otimes q) \otimes p \mapsto r \otimes (q \otimes p)$、$g \otimes p \mapsto p g$、および $p \otimes f \mapsto f p$ は、$P$、$Q$、および $R$ での同型 $\alpha \colon (R \circ Q) \circ P \to R \circ (Q \circ P)$、$\lambda \colon H_{\mathcal{B}} \circ P \to P$、および $\rho \colon P \circ H_{\mathcal{A}} \to P$ を定義します。それらは五角形と三角形を満たします。特に、$\mathcal{A}$ から $\mathcal{A}$ までのプロ関手は、積 $\circ$ とユニット $H_{\mathcal{A}}$ を含むモノイド カテゴリを形成します。
:::

::: proof
@eq:cody-product-rule と @thm:cody-fubini のデュアルにより、$((R \circ Q) \circ P)(d, a)$ と $(R \circ (Q \circ P))(d, a)$ は両方とも、トリプル $(r, q, p)$ のクラス $(r \otimes q) \otimes p$ と $r \otimes (q \otimes p)$ を持つ、$\mathcal{C} \times \mathcal{B}$ 上の $R(d, c) \times Q(c, b) \times P(b, a)$ のコエンドになります。これにより、$\alpha$ が得られます。マップ $\lambda$ および $\rho$ は、@eq:cody-co-yoneda-presheaf および @eq:cody-co-yoneda の同型写像です。

4 つの識別子の合成の各要素の形式は $((s \otimes r) \otimes q) \otimes p$ です。五角形の周りを往復して $s \otimes (r \otimes (q \otimes p))$ に送信します。三角形の場合は、$(q \otimes g) \otimes p \in (Q \circ H_{\mathcal{B}}) \circ P$ を使用します。マップ $\rho$ は $g q \otimes p$ を与えます。マップ $\alpha$ に $\lambda$ を続けると、$q \otimes p g$ が得られます。 2 つは @eq:cody-profunctor-rule によって等しくなります。
:::

## 代点としての関手

セットのマップは特別な関係であるため、関手 $F \colon \mathcal{A} \to \mathcal{B}$ は、$\mathcal{A}$ から $\mathcal{B}$ へ、そして 1 つ戻る $F^*(a, b) = \mathcal{B}(F(a), b)$ までのプロ関手 $F_*(b, a) = \mathcal{B}(b, F(a))$ を与えます。

$\mathcal{A}$ から $\mathcal{B}$ までの遠関子 $L$ は、複合射が
$$ L \to L \circ (R \circ L) \to (L \circ R) \circ L \to L , \qquad R \to (R \circ L) \circ R \to R \circ (L \circ R) \to R $$ {#eq:cody-profunctor-triangles}
アイデンティティです。最初のコンポジットは $\lambda \circ (\varepsilon \circ 1) \circ \alpha^{-1} \circ (1 \circ \eta) \circ \rho^{-1}$ で、2 番目は $\rho \circ (1 \circ \varepsilon) \circ \alpha \circ (\eta \circ 1) \circ \lambda^{-1}$ です。 @def:adj-unit-counitと比較してください。

::: proposition prop:cody-representable (ファンクターの随伴ペア)
$F \colon \mathcal{A} \to \mathcal{B}$ を小さなカテゴリ間の関手とする。次に、$F_*$ は $F^*$ に隣接したままになります。関手 $G \colon \mathcal{B} \to \mathcal{C}$ から小さなカテゴリ $G_* \circ F_* \cong (G \circ F)_*$ の場合。
:::

::: proof
共米田補題は $(F^* \circ F_*)(a', a) = \int^b \mathcal{B}(F(a'), b) \times \mathcal{B}(b, F(a)) \cong \mathcal{B}(F(a'), F(a))$ を与えます。ここで、$q \otimes p$ は $p \circ q$ になります。 $\eta$ が $f \in \mathcal{A}(a', a)$ を $F(f)$、つまり $F(f) \otimes 1$ に送信します。 $\varepsilon$ が $p \otimes q$ を、$p \in \mathcal{B}(b', F(a))$ と $q \in \mathcal{B}(F(a), b)$ とともに $q \circ p \in \mathcal{B}(b', b)$ に送信します。 $(q \circ F(f)) \circ p = q \circ (F(f) \circ p)$ であるため、これは明確に定義されています。

$p \in F_*(b, a)$ にしましょう。最初のコンポジットは、それを $p \otimes 1_a$、$p \otimes (1_{F(a)} \otimes 1_{F(a)})$、$(p \otimes 1_{F(a)}) \otimes 1_{F(a)}$、$p \otimes 1_{F(a)}$、および $p$ に送信します。 $q \in F^*(a, b)$ の場合、2 番目の複合値は $1_a \otimes q$ となり、次に $(1_{F(a)} \otimes 1_{F(a)}) \otimes q$、$1_{F(a)} \otimes (1_{F(a)} \otimes q)$、$1_{F(a)} \otimes q$、および $q$ になります。

最後のクレームでは、関手 $\mathcal{C}(c, G(-))$ に対する @thm:cody-co-yoneda による $\int^b \mathcal{C}(c, G(b)) \times \mathcal{B}(b, F(a)) \cong \mathcal{C}(c, G(F(a)))$ です。
:::

セットの場合、$F_*$ はマップ $F$ のグラフであり、$F^*$ は逆から読み取ったグラフです。各代弁子は $F_*$ の形式の右随伴項を持ちますか?これはべき等 (@sec:cody-karoubi) に依存します。

::: check chk:cody-profunctors
1. 1 つのオブジェクトと 1 つの射から $\mathcal{C}$ までのカテゴリ $\mathsf{1}$ の識別子は何ですか? $\mathcal{C}$ から $\mathsf{1}$ までの識別子は何ですか?また、$\mathsf{1}$ から $\mathsf{1}$ までの 2 つの混合物は何ですか?
2. $G$ と $H$ をグループとします。 $\mathsf{B}G$ から $\mathsf{B}H$ までの識別子とは何ですか?
3. @ex:cody-relations で、射 $u \to v$ を $B$ に追加します。 $Q(x, u)$ の要素を $Q(x, v)$ の要素に送信し、$P(v, 1)$ の要素を $P(u, 1)$ の要素に送信するとします。 $(Q \circ P)(x, 1)$の今のサイズはどれくらいですか？
:::
