---
title: ファンクターのテンソル積
---

右モジュールと左モジュールにはテンソル積があります。 presheaf と functor にもそれがありますか?

## 定義と例

::: definition def:cody-tensor (ファンクターのテンソル積)
$\mathcal{C}$ を小圏、$W \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ をプレシーフ、$F \colon \mathcal{C} \to \mathcal{E}$ を余完全圏への関手とします。 **関手のテンソル積** $W$ と $F$ がオブジェクトです
$$ W \otimes_{\mathcal{C}} F = \int^c W(c) \cdot F(c) \quad \text{of } \mathcal{E} . $$ {#eq:cody テンソル}
:::

$\mathcal{E} = \mathsf{Set}$ の場合、$(w, x)$ ペアのクラスに対して $w \otimes x$ と書きます。したがって、@eq:cody-functor-gluing はルール $w f \otimes x = w \otimes f x$ になります。

::: example ex:cody-tensors (5 つのテンソル積)
1. $\mathcal{C} = \mathsf{B}G$ および $\mathcal{E} = \mathsf{Set}$ の場合は、セット $X \times_G Y$ です。 @fig:cody-gluing は、$1 \otimes a = 2 \otimes b$、$1 \otimes b = 2 \otimes a$、$3 \otimes a = 3 \otimes b$ を示します。
2. $W = \mathcal{C}(-, a)$ については、$h \otimes x \mapsto h x$ (@thm:cody-co-yoneda) による $\mathcal{C}(-, a) \otimes_{\mathcal{C}} F \cong F(a)$ があります。同じく$W \otimes_{\mathcal{C}} \mathcal{C}(a, -) \cong W(a)$。 $R \otimes_R N \cong N$と$M \otimes_R R \cong M$を比較してください。
3. $W(c) = \{\ast\}$ の場合、ルールは $x \sim f x$ になるため、$W \otimes_{\mathcal{C}} F = \operatorname{colim} F$ になります。
4. $\mathcal{C}$ に準同型環 $R$ を持つ 1 つのオブジェクトがあるものとし、集合をアーベル群に、$\times$ を $\otimes_{\mathbb{Z}}$ に、関手を加法関手に置き換えます。次に、$W$ が右側のモジュール、$F$ が左側のモジュール、coend が $M \otimes_R N$ になります。 @exr:cody-ring-tensor が詳細を尋ねます。
5. $F = \mathsf{y} \colon \mathcal{C} \to [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ の場合、各オブジェクトの @eq:cody-co-yoneda-presheaf によって $W \otimes_{\mathcal{C}} \mathsf{y} \cong W$ が得られます。
:::

::: proposition prop:cody-tensor-hom (テンソルとオム)
$\mathcal{C}$ を小さくし、$\mathcal{E}$ を共完全で局所的に小さいものとします。プレシーフ $W$、関手 $F \colon \mathcal{C} \to \mathcal{E}$、オブジェクト $Z$ には全単射があります。
$$ \mathcal{E}(W \otimes_{\mathcal{C}} F, Z) \cong \operatorname{Nat}\bigl( W, \mathcal{E}(F(-), Z) \bigr) , $$ {#eq:cody-tensor-hom}
$W$ と $Z$ では自然です。したがって、$- \otimes_{\mathcal{C}} F$ は $Z \mapsto \mathcal{E}(F(-), Z)$ に隣接したままになり、コリミットを維持します。
:::

::: proof
@prop:cody-hom と @eq:cody-copower により、左側は $\int_c \mathcal{E}(W(c) \cdot F(c), Z) \cong \int_c \mathsf{Set}( W(c), \mathcal{E}(F(c), Z) )$ になります。 @prop:kan-end-nat でこの端は右側です。 $W$ と $Z$ ではすべての手順が自然です。左随伴はコリミットを維持します (@thm:adj-preserves-limits)。
:::

例 2 では、関手 $- \otimes_{\mathcal{C}} F$ は $\mathsf{y}(a)$ を $F(a)$ に送信します。 @thm:kan-yoneda-extensionの拡張子$\operatorname{Lan}_{\mathsf{y}} F$です。

## 共通エンドとしてのトレース

ホム関手は 2 つの変数の関手であるため、共終点を持ちます。ベクトル空間とは何でしょうか?カウエッジは、$f \colon V \to V'$ および $g \colon V' \to V$ の $V$ と $v_V(g \circ f) = v_{V'}(f \circ g)$ の準同型上のマップ $v_V$ のファミリーです。ご存知の 1 つは、トレースです。数字でチェックするには
$$ f = \begin{pmatrix} 1 & 2 \\ 0 & 1 \\ 3 & 0 \end{pmatrix} \colon K^2 \to K^3 , \qquad g = \begin{pmatrix} 1 & 0 & 2 \\ 1 & 1 & 0 \end{pmatrix} \colon K^3 \to K^2 . $$
行列 $g f$ は対角線 $7, 3$ を持ち、行列 $f g$ は対角線 $3, 1, 6$ を持ちます。どちらのトレースも $10$ です。

$n \ge 0$ の空間 $K^n$ は、同型クラスごとに 1 つのオブジェクトを持つ、有限次元空間の小さな完全なサブカテゴリ $\mathcal{M}$ を形成します。ベクトル空間で coend を取得するため、マップ $v_V$ は線形になります。

::: proposition prop:cody-trace (トレースはユニバーサルカウエッジです)
$K$ をフィールドとし、$T \colon \mathcal{M}^{\mathrm{op}} \times \mathcal{M} \to \mathsf{Vect}_K$ を関手 $T(V', V) = \operatorname{Hom}_K(V', V)$ とします。それから
$$ \int^{V} \operatorname{Hom}_K(V, V) \cong K , $$ {#eq:cody-trace}
ユニバーサル カウエッジはトレース $\operatorname{tr}_V \colon \operatorname{Hom}_K(V, V) \to K$ のファミリーです。
:::

::: proof
$f \colon V \to V'$ および $g \in T(V', V)$ には、$T(f, V)(g) = g \circ f$ および $T(V', f)(g) = f \circ g$ があります。したがって、カウエッジ条件は次のようになります。
$$ v_V(g \circ f) = v_{V'}(f \circ g) . $$ {#eq:cody-trace-cowedge}
両側が $\sum_{i, j} g_{ij} f_{ji}$ であるため、トレースは直線的であり、これを満たしています。

$v_V \colon \operatorname{Hom}_K(V, V) \to Z$ を @eq:cody-trace-cowedge との線形マップとする。すべての $V$ に対する $u \circ \operatorname{tr}_V = v_V$ を含む線形マップ $u \colon K \to Z$ は、$u(1) = v_K(1)$ を満たさなければなりません。これは、$\operatorname{tr}_K$ が $K$ のアイデンティティであるためです。したがって、$u$ はユニークです。 $z = v_K(1)$と$u(t) = t z$を入れます。 $V = K^n$ には $v_V(h) = \operatorname{tr}(h) z$ を表示する必要があります。 $h$ では両側が線形であるため、$h$ には行列ユニット $E_{ij}$ を使用できます。

$K$ を因数分解します。$E_{ij} = \iota_i \circ \pi_j$ があり、$\iota_i \colon K \to K^n$、$t \mapsto t e_i$、および $\pi_j \colon K^n \to K$ が $j$ 番目の座標になります。 @eq:cody-trace-cowedge により、
$$ v_V(E_{ij}) = v_V(\iota_i \circ \pi_j) = v_K(\pi_j \circ \iota_i) = v_K(\delta_{ij}) = \delta_{ij} \, z = \operatorname{tr}(E_{ij}) \, z . $$
$n = 0$ の場合、$\operatorname{Hom}_K(0, 0) = 0$ 以降、表示するものは何もありません。
:::

1 つの $n$ については、@prop:dual-trace-unique を比較します。 $\mathsf{Set}$ では、トレースは同じ関手のユニバーサル カウエッジではありません。マップ $h \mapsto \det(1 + h)$ は @eq:cody-trace-cowedge も満たします。つまり、行 $(1, -f)$ と $(g, 1)$ を含むブロック行列は、どちらかのブロックを消去することにより、行列式 $\det(1 + g f)$ と $\det(1 + f g)$ を持ちます。ただし、$h = 0$ と $h = \operatorname{diag}(1, -1)$ にはトレース $0$ があり、ここでの値は $1$ と $0$ です。したがって、これらのマップはトレースを考慮しません。

::: check chk:cody-tensor
1. $\mathcal{C}$ を 1 つの矢印 $f \colon 0 \to 1$ を持つカテゴリとする。セットの場合は $W \otimes_{\mathcal{C}} F$ を $W(0) \times F(0) \amalg W(1) \times F(1)$ の商として記述します。
2. $f = (1, 2)^{\top} \colon K \to K^2$ および $g = (3, 4) \colon K^2 \to K$ の $\operatorname{tr}(gf)$ および $\operatorname{tr}(fg)$ を計算します。
3. @prop:cody-trace の証明は、$v_V$ が線形であることをどこで使用していますか?
:::
