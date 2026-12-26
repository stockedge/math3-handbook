---
title: エンドとコエンド
---

このセクションでは、対角に沿った 2 つの変数の関手の両端と両端、両端と限界を定義します。彼らは、モジュールの点ごとの公式、自然変換、およびテンソル積を 1 つの表記法で記述します。

## カウウェッジとコーエンド

$H \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{E}$ を関数とします。 $f \colon c \to c'$ の場合、$(f, 1_c)$ と $(1_{c'}, f)$ の $H$ の値に $H(f, c) \colon H(c', c) \to H(c, c)$ と $H(c', f) \colon H(c', c) \to H(c', c')$ を書き込みます。

::: definition def:kan-coend (コエンドとエンド)
$H$ の *cowedge* は、次のような射の族 $w_c \colon H(c, c) \to e$ を持つオブジェクト $e$ です。
$$ w_c \circ H(f, c) = w_{c'} \circ H(c', f) \quad \text{for each } f \colon c \to c' . $$ {#eq:kan-cowedge}
$H$ の **coend** はユニバーサル カウエッジ $(\int^{c} H(c, c), w)$ です。各カウエッジ $(e, v)$ には、すべての $c$ に対して $u \circ w_c = v_c$ を持つ $u \colon \int^{c} H(c, c) \to e$ が 1 つだけ存在します。二重に、*ウェッジ* は $H(c, f) \circ w_c = H(f, c') \circ w_{c'}$ を備えたファミリー $w_c \colon e \to H(c, c)$ であり、*エンド* $\int_{c} H(c, c)$ はユニバーサル ウェッジです。
:::

::: lean def:kan-coend
:::

$\mathcal{C}$ small と $\mathcal{E} = \mathsf{Set}$ の場合、coend はセットです
$$ \int^{c} H(c, c) = \Big( \coprod_c H(c, c) \Big) \Big/ \big( H(f, c)(x) \sim H(c', f)(x) \text{ for } f \colon c \to c' \text{ and } x \in H(c', c) \big) , $$
ルールによって生成される同値関係まで。これは、@def:lim-equalizer と同様、2 つのマップ $\coprod_{f} H(c', c) \to \coprod_c H(c, c)$ のコイコライザーです。最後は、各 $f \colon c \to c'$ の $H(c, f)(x_c) = H(f, c')(x_{c'})$ を含むファミリー $(x_c) \in \prod_c H(c, c)$ のセットです。 @fig:kan-coend は条件 @eq:kan-cowedge を描画し、1 つの coend と 1 つの end を計算します。

::: figure fig:kan-coend {fig=f6-kan-coend width=0.95}
カウエッジ条件、および $\mathsf{B}S_3$ のホム関手の共終端。左: $H \colon \mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathcal{E}$ のカウエッジは、$f \colon c \to c'$ ごとに $w_c \circ H(f, c) = w_{c'} \circ H(c', f)$ となるようなファミリー $w_c \colon H(c, c) \to e$ です。コエンドはユニバーサルカウウェッジです。右: $\mathcal{C} = \mathsf{B}S_3$ および $H$ の場合、ホム関手、$H(\ast, \ast) = S_3$、および $f$ は、$x \mapsto x f$ および $x \mapsto f x$ によって機能します。 coend は $S_3$ から $x f \sim f x$ までで、共役クラスのセット: $1$、$2$、および $3$ 要素を含む $3$ クラスです。プログラムはクラスを計算し、最後にすべての $f$ の要素 $a$ と $f a = a f$ のセットを計算します。 $S_3$の中心は$\{1\}$なので、端には$1$の要素があります。
:::

3 つの例が続きます。

1. *共役クラス。* 群 $G$ と $\mathsf{B}G$ のホム関手の場合、ルール $x f \sim f x$ は $y = x f$ を持つ $y \sim f y f^{-1}$ です。したがって、共終端は $G$ (@def:act-conjugacy-class) の共役クラスの集合であり、終端は中心 (@def:hom-center) です。
2. *バランスのとれた積。* $A$ を右側、$X$ を左側の $H$ セットとし、$H$ が最初の変数の $A$ を介して $A \times X$ と 2 番目の変数の $X$ に作用するようにします。 $\mathsf{B}H$ 上の coend は、$(a h, x) \sim (a, h \cdot x)$ までのペアのセット $A \times_H X$ です。 $A = G$ の場合、@eq:kan-induced の誘導された $G$ セットです。
3. *自然な変換。* 次の命題は、終点として $\operatorname{Nat}(F, G)$ と書きます。 $\mathsf{B}G$ の恒等関手については、再び中心を与えます。

::: proposition prop:kan-end-nat (目的としての自然な変化)
$\mathcal{C}$ を小さくし、$\mathcal{D}$ を局所的に小さくし、$F, G \colon \mathcal{C} \to \mathcal{D}$ を関手とする。それから
$$ \operatorname{Nat}(F, G) = \int_{c} \mathcal{D}(F(c), G(c)) , $$ {#eq:kan-end-nat}
$\mathcal{C}^{\mathrm{op}} \times \mathcal{C}$ 上の関手 $(c', c) \mapsto \mathcal{D}(F(c'), G(c))$ の終わり。
:::

::: proof
終端の要素はファミリー $\alpha_c \in \mathcal{D}(F(c), G(c))$ です。 $f \colon c \to c'$ の場合、マップ $H(c, f)$ は $\alpha_c$ を $G(f) \circ \alpha_c$ に送信し、$H(f, c')$ は $\alpha_{c'}$ を $\alpha_{c'} \circ F(f)$ に送信します。したがって、家族の条件は $G(f) \circ \alpha_c = \alpha_{c'} \circ F(f)$ であり、これは $\alpha$ の性質です。
:::

::: lean prop:kan-end-nat
:::

## 共通エンドとしての点単位の式

::: proposition prop:kan-coend-formula (The pointwise formula as a coend) {lean="none: Mathlib has the coend as a colimit but no computation of it for sets and no link to the pointwise left Kan extension, and comparing the two colimits is long"}
$K \colon \mathcal{C} \to \mathcal{D}$ と $F \colon \mathcal{C} \to \mathsf{Set}$ を関手とし、$\mathcal{C}$ を小さくし、$\mathcal{D}$ を局所的に小さくします。それから
$$ (\operatorname{Lan}_K F)(d) \cong \int^{c} \mathcal{D}(K(c), d) \times F(c) . $$ {#eq:kan-coend-formula}
:::

::: proof
$H(c', c) = \mathcal{D}(K(c'), d) \times F(c)$を入れてください。 $f \colon c \to c'$ の場合、マップ $H(f, c)$ は $(a, x)$ を $(a \circ K(f), x)$ に送信し、$H(c', f)$ は $(a, x)$ を $(a, F(f)(x))$ に送信します。したがって、coend は $(a, x)$ から $(a \circ K(f), x) \sim (a, F(f)(x))$ までのペアのセットです。これは、@sec:kan-pointwise が $F \circ P_d$ のコリミットに対して $f \colon (c, a \circ K(f)) \to (c', a)$ と与える関係なので、@eq:kan-pointwise が主張を与えます。
:::

共完全 $\mathcal{E}$ と $F \colon \mathcal{C} \to \mathcal{E}$ の場合、積 $\mathcal{D}(K(c), d) \times F(c)$ は、射 $K(c) \to d$ ごとに 1 つずつ、$F(c)$ のコピーの共積となり、式は同じ形式で成立します。

## coend としてのモジュールのテンソル積 {#sec:kan-link-a6 link=A6}

このセクションはその章を A6 にリンクしており、本の残りの部分はそれに依存しません。環 $R$ は 1 つのオブジェクトを持つ圏であり、その原点集合 $R$ はアーベル群であり、その構成は乗算です。右側の $R$ モジュール $M$ は、射法で加法的な $R^{\mathrm{op}}$ の関手であり、左側のモジュール $N$ は、$R$ の関手です。集合の積をアーベル群のテンソル積で置き換え、関手 $(\ast, \ast) \mapsto M \otimes_{\mathbb{Z}} N$ を形成します。アーベル群 $e$ に対するカウエッジは、すべての $r$ に対する $w(m r \otimes n) = w(m \otimes r n)$ との準同型 $w \colon M \otimes_{\mathbb{Z}} N \to e$ になります。これらは $M \times N \to e$ と @def:tnsm-balanced-map のバランスのとれたマップです。したがって、この関手の余端はユニバーサルバランスマップであり、これは @thm:tnsm-universal による [[tensor-product-modules|モジュールのテンソル積]] $M \otimes_R N$ の @def:tnsm-tensor-product です。 @sec:tnsm-construction の構造は、このコエンドのコイコライザー式です。

::: check chk:kan-coends
1. $\mathsf{B}(\mathbb{Z}/3)$ のホム関手の coend と end を計算します。
2. ポセット $\mathsf{2}$ のホム関手の coend と end を計算します。
3. $A$ を正しい $H$ セットとする。左から $H$ がそれ自体に作用する $A \times_H H \cong A$ を示します。
:::
