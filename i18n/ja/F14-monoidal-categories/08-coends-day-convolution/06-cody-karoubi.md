---
title: カルービ封筒
---

平面の線への投影 $e$ は $e^2 = e$ を満たし、線はその画像です。一部のカテゴリでは、$e^2 = e$ の射には画像がありません。不足しているオブジェクトを追加できますか?

## 冪等と分割

オブジェクト $A$ の *冪等* は、$e \colon A \to A$ と $e \circ e = e$ の射です。 $e$ の *分割* は、オブジェクト $B$ と射 $r \colon A \to B$ および $s \colon B \to A$ と $s \circ r = e$ および $r \circ s = 1_B$ で構成されます。 1 つある場合は、$e$ が *分割* されます。セットとベクトル空間については、$B$ として $e$ のイメージを取得できます。各関数は分割を繰り返します。分割は同型に至るまで一意です。2 番目の $(B', r', s')$ では $(r s')(r' s) = r e s = (r s)(r s) = 1_B$ が得られ、同様に $(r' s)(r s') = 1_{B'}$ が得られます。

::: definition def:cody-karoubi (カルービ封筒)
カテゴリ $\mathcal{C}$ の **Karoubi エンベロープ** $\operatorname{Kar}(\mathcal{C})$ は、オブジェクト $A$ のペア $(A, d)$ と $A$ 上の冪等 $d$ をオブジェクトとして持っています。射 $(A, d) \to (B, e)$ は射 $f \colon A \to B$ です。
$$ e \circ f \circ d = f . $$ {#eq:cody-karoubi}
構成は$\mathcal{C}$で、$(A, d)$の正体は$d$です。関手 $J \colon \mathcal{C} \to \operatorname{Kar}(\mathcal{C})$ は、$A$ を $(A, 1_A)$ に送信し、$f$ を $f$ に送信します。
:::

@eq:cody-karoubi、$e \circ f = f = f \circ d$ による。したがって、$d$ は恒等式であり、合成はやはり射です。 $(A, d)$ は $d$ のイメージと考えてください。

::: example ex:cody-walking (もう 1 つの冪等を持つモノイド)
$\mathcal{C}$ に 1 つのオブジェクト $\ast$ と、$e^2 = e$ との射 $1$ および $e$ があるとします。ここでは、$e$ は分割されません。$r s = 1$ は $r = s = 1$ を与え、次に $s r = 1 \ne e$ を与えます。

エンベロープには $(\ast, 1)$ と $(\ast, e)$ という 2 つのオブジェクトがあります。 $(\ast, 1)$ の準同型は $1$ と $e$ です。他の 2 つのオブジェクト間では、順に射は $e$ (@fig:cody-karoubi) のみです。 $e$ で与えられる 2 つの射について、$r \colon (\ast, 1) \to (\ast, e)$ および $s \colon (\ast, e) \to (\ast, 1)$ と書きます。現在、$e = s \circ r$、そして $r \circ s$ は $(\ast, e)$ の正体です。
:::

::: figure fig:cody-karoubi {fig=f14-cody-karoubi width=0.85}
左: 1 つのオブジェクトと 1 つのべき等 $e$ を含むカテゴリ。右: カルービの封筒。ここで、$e$ は新しいオブジェクト $(\ast, e)$ を因数分解します。
:::

## 普遍的な性質

::: theorem thm:cody-karoubi (Karoubi エンベロープの普遍的な性質)
$\mathcal{C}$ をカテゴリとします。

1. 関手 $J \colon \mathcal{C} \to \operatorname{Kar}(\mathcal{C})$ は完全に忠実であり、$\operatorname{Kar}(\mathcal{C})$ の各冪等は分割されます。
2. $\mathcal{D}$ を各冪等が分割されるカテゴリとする。 $J$ に沿った制限は、カテゴリ $[\operatorname{Kar}(\mathcal{C}), \mathcal{D}] \to [\mathcal{C}, \mathcal{D}]$ と同等です。
:::

::: proof
*パート 1.* $(A, 1)$ から $(B, 1)$ までの射は、すべて $\mathcal{C}$ の射 $A \to B$ です。 $g$ を $(A, d)$ の冪等とします。この場合、$g$ は $\mathcal{C}$ と $d g = g = g d$ のべき等であるため、$(A, g)$ はオブジェクトになります。 $\mathcal{C}$ の射 $g$ は、$r \colon (A, d) \to (A, g)$ と $s \colon (A, g) \to (A, d)$ を与えます。 $s r = g$ があり、$r s = g$ は $(A, g)$ の正体です。

*2 つの特別な射。* オブジェクト $(A, d)$ の場合、射 $d$ は、$r_d s_d = 1$ および $s_d r_d = J(d)$ とともに $r_d \colon J(A) \to (A, d)$ および $s_d \colon (A, d) \to J(A)$ を与えます。射 $f \colon (A, d) \to (B, e)$ の場合、次のようになります。
$$ f = r_e \circ J(f) \circ s_d . $$ {#eq:cody-karoubi-factor}

*パート 2、完全に忠実です。* $F, G \colon \operatorname{Kar}(\mathcal{C}) \to \mathcal{D}$ を関手とし、$\tau \colon F J \to G J$ を自然な変換とします。 $\bar\tau \colon F \to G$ が $\tau$ に制限される場合、$r_d$ の自然性は $\bar\tau_{(A, d)} = \bar\tau_{(A, d)} F(r_d) F(s_d) = G(r_d) \, \tau_A \, F(s_d)$ を与えるため、$\bar\tau$ は一意になります。これを定義として受け入れてください。 $d = 1$ の場合は、$\tau_A$ になります。それは自然です: $f \colon (A, d) \to (B, e)$ の場合、@eq:cody-karoubi-factor と $\tau$ の自然性により、
$$ \begin{aligned} \bar\tau_{(B, e)} F(f) &= G(r_e) \, \tau_B \, F(s_e r_e) \, F J(f) \, F(s_d) = G(r_e) \, \tau_B \, F J(e f) \, F(s_d) = G(r_e) \, G J(f) \, \tau_A \, F(s_d) , \\ G(f) \bar\tau_{(A, d)} &= G(r_e) \, G J(f) \, G(s_d r_d) \, \tau_A \, F(s_d) = G(r_e) \, G J(f d) \, \tau_A \, F(s_d) = G(r_e) \, G J(f) \, \tau_A \, F(s_d) . \end{aligned} $$

*パート 2、基本的に全射法です。* $F \colon \mathcal{C} \to \mathcal{D}$ を関手とします。オブジェクト $(A, d)$ ごとに、べき等 $F(d)$ の分割 $\rho_d \colon F(A) \to \bar F(A, d)$、$\sigma_d \colon \bar F(A, d) \to F(A)$ を選択します。 $d = 1_A$ の場合は、アイデンティティを持つ $\bar F(A, 1) = F(A)$ を選択します。 $f \colon (A, d) \to (B, e)$の場合は$\bar F(f) = \rho_e \circ F(f) \circ \sigma_d$と入力します。これは関手です。 ID $d$ は $\rho_d \sigma_d \rho_d \sigma_d = 1$ になります。 $g \colon (B, e) \to (C, c)$ の場合は、$\bar F(g) \bar F(f) = \rho_c F(g) \sigma_e \rho_e F(f) \sigma_d = \rho_c F(g e f) \sigma_d = \bar F(g f)$ になります。アイデンティティの選択により、$\bar F \circ J = F$。したがって、制限は等価です (@thm:eqv-criterion)。
:::

$\mathsf{Set}$ では、それぞれのべき等が分割され、$\operatorname{Kar}(\mathcal{C}^{\mathrm{op}}) = \operatorname{Kar}(\mathcal{C})^{\mathrm{op}}$ になります。したがって、カテゴリとそのエンベロープは同じプレシーブ ($[\operatorname{Kar}(\mathcal{C})^{\mathrm{op}}, \mathsf{Set}] \simeq [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$) を持ちます。リングについては@thm:mrt-moritaを比較してください。

## リニアバージョン

モジュールの場合は、直接和も必要です。 $\mathcal{C}$ を $K$ 線形圏とします。そのオム セットはベクトル空間であり、合成は双線形です。 $\mathcal{C}^{\oplus}$ がオブジェクトとして $n \ge 0$ を持つ有限シーケンス $(A_1, \ldots, A_n)$ を持ち、射として行列の乗算を伴う射の行列を持つものとします。 $\mathcal{C}^{\oplus}$ では、シーケンスはその項の直接和です。

::: proposition prop:cody-linear (線形エンベロープ)
$\mathcal{C}$ を $K$ 線形圏とし、$\mathcal{D}$ をそれぞれのべき等が分割される有限直和を持つ $K$ 線形圏とする。 $\mathcal{C} \to \operatorname{Kar}(\mathcal{C}^{\oplus})$ に沿った制限は、$K$ 線形関手のカテゴリと $\mathcal{D}$ の間の等価性です。
:::

::: proof
線形関手は、方程式 $\pi_i \iota_j = \delta_{ij}$ および $\sum_i \iota_i \pi_i = 1$ で与えられる有限の直接和を保持します。したがって、$\mathcal{C}$ 上の線形関手 $F$ は、$\bigoplus_i F(A_i)$ によってシーケンスに拡張され、$(F(f_{ij}))$ によって行列に拡張されます。これが同型に到達する唯一の方法です。変換は対角行列によって拡張されます。したがって、$\mathcal{C} \to \mathcal{C}^{\oplus}$ に沿った制限は同等です。 2 番目のステップでは、@thm:cody-karoubi を使用します。$F$ が線形であれば、関手 $\bar F(f) = \rho_e F(f) \sigma_d$ は線形になります。
:::

$K$ 代数 $R$ の場合、1 つのオブジェクトを持つカテゴリとして見られ、$\mathcal{C}^{\oplus}$ は自由権モジュール $R^n$ のカテゴリです。そのエンベロープは、有限生成射影モジュール (@exr:cody-projective) のカテゴリです。 $R = K \times K$ および $R$ のべき等 $(1, 0)$ の場合、新しいオブジェクトは $K \times 0$ です。 $R^n$ のディメンションは $K$ よりも $2n$ であるため、無料ではありません。

## 右随伴詞を持つ前置詞

$\mathcal{C}$ のプレシーフは、$\mathcal{C}$ への射を 1 つ持つ圏 $\mathsf{1}$ の識別子です。 @prop:cody-representable により、$\mathcal{C}(-, a)$ は右随伴結合を持ちます。他にもいますか？

::: proposition prop:cody-cauchy (冪等と随伴を分割する)
$\mathcal{C}$ を小さなカテゴリとします。 $\mathcal{C}$ の各冪等は、右随伴を持つ $\mathsf{1}$ から $\mathcal{C}$ までの各識別子が、あるオブジェクト $a$ の $\mathcal{C}(-, a)$ と同型である場合にのみ分割されます。
:::

::: proof
$P \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ に右側の随伴 $Q \colon \mathcal{C} \to \mathsf{Set}$ を持たせます。ユニット $\eta$ は、$\int^c Q(c) \times P(c)$ の要素を選択します。 1 つのオブジェクト $b$ に対する $q_0 \in Q(b)$ と $p_0 \in P(b)$ のペアのクラス $q_0 \otimes p_0$ です。カウントユニットは自然ファミリー $\varepsilon \colon P(c) \times Q(c') \to \mathcal{C}(c, c')$ です。 @eq:cody-profunctor-triangles の 2 つのコンポジットは次のようになります。
$$ p_0 \, \varepsilon(p, q_0) = p , \qquad \varepsilon(p_0, q) \, q_0 = q \qquad \text{for all } p \in P(c), \; q \in Q(c') . $$ {#eq:コーディ-コーシー}
$e = \varepsilon(p_0, q_0) \colon b \to b$を入れてください。 $\varepsilon$ および @eq:cody-cauchy、$e \circ \varepsilon(p, q_0) = \varepsilon(p_0 \, \varepsilon(p, q_0), q_0) = \varepsilon(p, q_0)$ の性質により。 $p = p_0$ の場合は、$e^2 = e$ となります。したがって、$p \mapsto \varepsilon(p, q_0)$ は、$P(c)$ から、$e h = h$ を含むすべての $h \colon c \to b$ のセット $P_e(c)$ へのマップです。 $\varepsilon(p_0 h, q_0) = e h = h$ なので、その逆は $h \mapsto p_0 h$ です。したがって、$P \cong P_e$。

*べき等性を分割すると表現可能性が得られます。* $e = s r$ を $r s = 1_a$ とします。この場合、$h \mapsto r h$ は、逆 $k \mapsto s k$ を含む全単射 $P_e(c) \to \mathcal{C}(c, a)$ になります。つまり$P \cong \mathcal{C}(-, a)$。

*表現性により分割が可能になります。* $e$ を $b$ の冪等とします。プレシーフ $P_e$ には、ユニット $e \otimes e$ とユニット $\varepsilon(h, k) = k h$ を持つ右隣接 $Q_e(c) = \{ k \colon b \to c \mid k e = k \}$ があります。方程式 @eq:cody-cauchy は $e \circ e h = h$ と $k e \circ e = k$ です。仮定により、同型 $\mathcal{C}(-, a) \cong P_e$ が存在します。 $s \in P_e(a)$ を $1_a$ のイメージとします。次に、各 $h \in P_e(c)$ は、ちょうど 1 つの $k \colon c \to a$ の $s k$ になります。 $h = e$ の場合、$r \colon b \to a$ と $s r = e$ が与えられます。現在は $s (r s) = e s = s = s \, 1_a$ なので、$r s = 1_a$ になります。
:::

::: check chk:cody-karoubi
1. $\operatorname{Kar}(\mathcal{C})$ では、一般的に $1_A$ が $(A, d)$ から $(A, d)$ への射ではないのはなぜですか?
2. $e$ を $B$ で分割します。 $\operatorname{Kar}(\mathcal{C})$ で $(A, e) \cong (B, 1_B)$ を表示します。
3. $G$ をグループとします。 $\operatorname{Kar}(\mathsf{B}G)$とは何ですか?
:::
