---
title: 等価物
---

行列から有限次元空間への関手 $n \mapsto K^n$ は等価 (@thm:eqv-mat-vect) であり、積を尊重します。各空間の基礎を必要とするその逆も、それらを尊重しますか?まず、随伴関数に関するより一般的な質問に答えます。

## 随伴ペア

$L \colon \mathcal{C} \to \mathcal{D}$ を $R \colon \mathcal{D} \to \mathcal{C}$ に隣接させて、ユニット $\eta \colon 1 \Rightarrow R \circ L$ とユニット $\varepsilon \colon L \circ R \Rightarrow 1$ を付けます。射 $h \colon L(A) \to X$ は転置 $R(h) \circ \eta_A \colon A \to R(X)$ を持ち、$f \colon A \to R(X)$ は転置 $\varepsilon_X \circ L(f) \colon L(A) \to X$ を持ちます。これらは逆全単射 (@thm:adj-unit-counit) です。

::: theorem thm:mnct-adjoint (随伴関手のモノイド構造)
$\mathcal{C}$ と $\mathcal{D}$ をモノイド カテゴリとし、上記のように $L \dashv R$ とします。

1. $(L, \psi, \psi_0)$ が oplax モノイドである場合、$R$ は次の lax モノイドです。
$$ \varphi_{X, Y} = R\bigl( (\varepsilon_X \otimes \varepsilon_Y) \circ \psi_{R(X), R(Y)} \bigr) \circ \eta_{R(X) \otimes R(Y)} , \qquad \varphi_0 = R(\psi_0) \circ \eta_I . $$ {#eq:mnct-mate}
2. $(R, \varphi, \varphi_0)$ が緩いモノイドである場合、$L$ は次のようなオプラックス モノイドです。
$$ \psi_{A, B} = \varepsilon_{L(A) \otimes L(B)} \circ L\bigl( \varphi_{L(A), L(B)} \circ (\eta_A \otimes \eta_B) \bigr) , \qquad \psi_0 = \varepsilon_I \circ L(\varphi_0) . $$ {#eq:mnct-mate-back}
3. これら 2 つのルールは互いに逆です。これらは、$L$ の oplax 構造と $R$ の lax 構造の間の全単射を与えます。
4. $\psi$と$\varphi$を対応させ、$\psi$と$\psi_0$を同型とする。この場合、$\eta$ と $\varepsilon$ は、@prop:mnct-compose の合成 $R \circ L$ と $L \circ R$ に対するモノイド自然変換です。
:::

射 $\psi$ および $\varphi$ は *メイト* と呼ばれます。 @fig:mnct-mates は、一方が他方になる様子を示しています。証明の計画: @eq:mnct-mate を、複合材料間の 2 つの方程式、@eq:mnct-mate-counit と @eq:mnct-mate-unit として書きます。次に、両側の転置をとり、すべての $\varepsilon$ を左に移動することによって、$\varphi$ の各公理を証明します。

::: figure fig:mnct-mates {fig=f14-mnct-mates width=0.95}
左随伴 $L$ 上の oplax 構造は、右随伴 $R$ 上の lax 構造になります。上部と右側の 3 つの矢印はユニット $\eta$、次に $R$ が $\psi$ に適用され、次に $R$ が 2 つのユニットに適用されます。それらのコンポジットは $\varphi$ です。下の行は、自由ベクトル空間と忘却関手の場合です。
:::

::: proof
*メイトに関する 2 つの式。* @eq:mnct-mate の最初の式は、$\varphi_{X, Y}$ が $(\varepsilon_X \otimes \varepsilon_Y) \circ \psi_{R(X), R(Y)}$ の転置であることを示しています。同様に、
$$ \varepsilon_{X \otimes Y} \circ L(\varphi_{X, Y}) = (\varepsilon_X \otimes \varepsilon_Y) \circ \psi_{R(X), R(Y)} . $$ {#eq:mnct-mate-counit}
@eq:mnct-mate-back の最初の式は、$\psi_{A, B}$ が $\varphi_{L(A), L(B)} \circ (\eta_A \otimes \eta_B)$ の転置であることを示しています。同様に、
$$ R(\psi_{A, B}) \circ \eta_{A \otimes B} = \varphi_{L(A), L(B)} \circ (\eta_A \otimes \eta_B) . $$ {#eq:mnct-mate-unit}
$\varphi$ と $\psi$ は自然なものとします。すべての $X, Y$ の @eq:mnct-mate-counit は、すべての $A, B$ の @eq:mnct-mate-unit と同等であると主張します。最初のものが成り立つと仮定します。 @eq:mnct-mate-unit の右辺の転置は次のとおりです。
$$ \begin{aligned} \varepsilon_{L(A) \otimes L(B)} \circ L(\varphi_{L(A), L(B)}) \circ L(\eta_A \otimes \eta_B) &= (\varepsilon_{L(A)} \otimes \varepsilon_{L(B)}) \circ \psi_{RL(A), RL(B)} \circ L(\eta_A \otimes \eta_B) \\ &= (\varepsilon_{L(A)} \otimes \varepsilon_{L(B)}) \circ (L(\eta_A) \otimes L(\eta_B)) \circ \psi_{A, B} = \psi_{A, B} , \end{aligned} $$
$\psi$ の自然性と三角形の恒等式 (@def:adj-unit-counit) によって。左辺の転置も$\psi_{A, B}$なので、@eq:mnct-mate-unitが成り立ちます。もう一方の方向はデュアルです。それぞれが自然な変換の複合体であるため、2 つの公式は自然なファミリーを与えます。したがって、@eq:mnct-mate と @eq:mnct-mate-back は自然変換では互いに逆になります。 $\varphi_0$ と $\psi_0$ についても、相互に転置されているため、これが当てはまります。

*3 つの要素。* $\psi$ を oplax とし、$\varphi$ をそのメイトとします。 $R$を@eq:mnct-lax-assocと表示します。必要に応じて $\varepsilon \otimes \varepsilon \otimes \varepsilon$ を括弧で書き、$\varepsilon$ のインデックスは省略します。 $R(\alpha) \circ \varphi_{X \otimes Y, Z} \circ (\varphi_{X, Y} \otimes 1)$ の転置は次のとおりです。
$$ \begin{aligned} \alpha \circ \varepsilon \circ L(\varphi_{X \otimes Y, Z}) \circ L(\varphi_{X, Y} \otimes 1) &= \alpha \circ (\varepsilon \otimes \varepsilon) \circ \psi_{R(X \otimes Y), R(Z)} \circ L(\varphi_{X, Y} \otimes 1) \\ &= \alpha \circ \bigl( (\varepsilon \circ L(\varphi_{X, Y})) \otimes \varepsilon \bigr) \circ \psi_{R(X) \otimes R(Y), R(Z)} \\ &= \alpha \circ ((\varepsilon \otimes \varepsilon) \otimes \varepsilon) \circ (\psi_{R(X), R(Y)} \otimes 1) \circ \psi_{R(X) \otimes R(Y), R(Z)} \\ &= (\varepsilon \otimes (\varepsilon \otimes \varepsilon)) \circ \alpha \circ (\psi_{R(X), R(Y)} \otimes 1) \circ \psi_{R(X) \otimes R(Y), R(Z)} . \end{aligned} $$
ステップは、@eq:mnct-mate-counit、$\psi$ の自然性、再び @eq:mnct-mate-counit、そして $\alpha$ の自然性です。同様に、$\varphi_{X, Y \otimes Z} \circ (1 \otimes \varphi_{Y, Z}) \circ \alpha$ の転置は次のようになります。
$$ (\varepsilon \otimes (\varepsilon \otimes \varepsilon)) \circ (1 \otimes \psi_{R(Y), R(Z)}) \circ \psi_{R(X), R(Y) \otimes R(Z)} \circ L(\alpha) . $$
オブジェクト $R(X)$、$R(Y)$、および $R(Z)$ では、この 2 つは @eq:mnct-oplax-assoc によって等しくなります。したがって、@eq:mnct-lax-assoc の 2 つの辺は等しいです。

*単位。* $R(\lambda_X) \circ \varphi_{I, X} \circ (\varphi_0 \otimes 1)$ の移調は次のとおりです。
$$ \lambda_X \circ (\varepsilon_I \otimes \varepsilon_X) \circ \psi_{R(I), R(X)} \circ L(\varphi_0 \otimes 1) = \lambda_X \circ (\psi_0 \otimes \varepsilon_X) \circ \psi_{I, R(X)} = \varepsilon_X \circ \lambda_{LR(X)} \circ (\psi_0 \otimes 1) \circ \psi_{I, R(X)} . $$
$\psi$ の自然性を $\varepsilon_I \circ L(\varphi_0) = \psi_0$ で使用し、次に $\lambda$ の自然性を使用しました。 @eq:mnct-oplax-unit による最後のマップは、$\lambda_{R(X)}$ の転置である $\varepsilon_X \circ L(\lambda_{R(X)})$ です。 $\rho$の方程式も同様に証明されます。これはパート 1 を証明します。パート 2 は反対のカテゴリのパート 1 であり、$R^{\mathrm{op}}$ は $L^{\mathrm{op}}$ の左随伴であり、パート 3 が続きます。

*パート 4.* 複合 $R \circ L$ は $\chi = R(\psi^{-1}) \circ \varphi_{L(A), L(B)}$ という構造を持ち、@eq:mnct-mate-unit は $\eta_{A \otimes B} = \chi_{A, B} \circ (\eta_A \otimes \eta_B)$ となります。これは、$\eta$ に対する @eq:mnct-transformation の最初の方程式です。複合 $L \circ R$ は $L(\varphi_{X, Y}) \circ \psi_{R(X), R(Y)}^{-1}$ の構造を持ち、@eq:mnct-mate-counit は $\varepsilon$ の方程式です。 @eq:mnct-transformationの単位式は$\eta_I = R(\psi_0^{-1}) \circ \varphi_0$、$\varepsilon_I \circ L(\varphi_0) \circ \psi_0^{-1} = 1_I$となります。これらは、@eq:mnct-mate の $\varphi_0$ および @eq:mnct-mate-back の $\psi_0$ の式に従います。
:::

自由ベクトル空間関手の場合は、$\psi(e_{(x, y)}) = e_x \otimes e_y$。この定理により、忘却関手は緩い構造 $(v, w) \mapsto e_{(v, w)} \mapsto e_v \otimes e_w \mapsto v \otimes w$ を与えられます。したがって、強い左アジョイントは緩くて、多くの場合強くない右アジョイントを与えます。

## モノイダル圏の等価性

::: definition def:mnct-monoidal-equivalence (モノイド等価性)
**モノイド同値**は、$F$ が圏の同値となるような強力なモノイド関手 $(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ です。存在する場合、$\mathcal{C}$ と $\mathcal{D}$ はモノイド的に等価です。
:::

この定義では、逆関手については何も問われません。 @thm:adj-adjoint-equivalence により、各同値は随伴準逆逆を持ちます。つまり、三角形恒等式を満たす自然同型 $\eta \colon 1 \Rightarrow G \circ F$ および $\varepsilon \colon F \circ G \Rightarrow 1$ を持つ関手 $G$ です。

::: theorem thm:mnct-equivalence (モノイド等価性の逆)
$(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ をモノイド等価とし、$(G, \eta, \varepsilon)$ を $F$ の随伴準逆行列とします。この場合、$G$ 上には強力なモノイド構造 $(\gamma, \gamma_0)$ が 1 つだけ存在し、その $\eta$ と $\varepsilon$ はモノイドの自然変換です。
:::

::: proof
*存在。* 関手 $F$ は $G$ に左随伴であり、$(F, \varphi^{-1}, \varphi_0^{-1})$ は oplax です。 @thm:mnct-adjoint により、$G$ は、$\eta$ と $\varepsilon$ がモノイドである緩い構造 $(\gamma, \gamma_0)$ を取得します。式 @eq:mnct-mate は、$\gamma$ と $\gamma_0$ が同型写像の合成であることを示しており、その構造は強力です。

*一意性* $\varepsilon$ がモノイダルの場合、
$$ \varepsilon_{X \otimes Y} \circ F(\gamma_{X, Y}) \circ \varphi_{G(X), G(Y)} = \varepsilon_X \otimes \varepsilon_Y , \qquad \varepsilon_I \circ F(\gamma_0) \circ \varphi_0 = 1_I . $$
ここでは、$F(\gamma_{X, Y})$ と $F(\gamma_0)$ を除くすべてのマップに同型写像が与えられているため、これら 2 つが決定されます。 $F$は忠実(@thm:eqv-criterion)なので、$\gamma$と$\gamma_0$が決まります。
:::

任意の準逆関数の場合、このステートメントは false になります。 $K$ に要素 $c \neq 0, 1$ があるとします。 $\mathsf{Vect}_K$ 上の $F = G = 1$ を考えます。ここで、$F$ は、$\varepsilon = 1$ と $\eta = c$ を含む構造としてアイデンティティ マップを持ちます。 $\varepsilon$ がモノイドの場合、$\gamma = 1$、その後 $\eta$ は $c = c^2$ に対してのみモノイドになります。しかし、$c^2 \neq c$。

## 構造物の輸送

製品を同等のカテゴリ (スケルトンなど) に移動できますか?

::: proposition prop:mnct-transport (モノイダル構造の輸送)
$\mathcal{D}$ をモノイダル圏、$\mathcal{C}$ を圏、$F \colon \mathcal{C} \to \mathcal{D}$ を完全に忠実な関手とします。選択するとします

- すべてのオブジェクト $A$ および $\mathcal{C}$ の $B$、$\mathcal{C}$ のオブジェクト $A \boxtimes B$ および同型写像 $\varphi_{A, B} \colon F(A) \otimes F(B) \to F(A \boxtimes B)$。
- $\mathcal{C}$ のオブジェクト $J$ と同型写像 $\varphi_0 \colon I \to F(J)$。

次に、オブジェクト上の積 $A \boxtimes B$ と、$(F, \varphi, \varphi_0)$ が強力なモノイダル関手となる単位 $J$ を持つ、$\mathcal{C}$ 上にモノイド構造が 1 つだけ存在します。
:::

$F$ が準逆 $G$ と等価である場合、マップ $\varepsilon^{-1}$ を持つ $A \boxtimes B = G(F(A) \otimes F(B))$ および $J = G(I)$ という選択肢が存在します。

::: proof
$f \colon A \to A'$ および $g \colon B \to B'$ の場合、$\varphi$ の自然性には次のことが必要です。
$$ F(f \boxtimes g) = \varphi_{A', B'} \circ (F(f) \otimes F(g)) \circ \varphi_{A, B}^{-1} . $$
$F$ は完全に忠実であるため、ちょうど 1 つの射 $f \boxtimes g$ がこれを満たします。また、$\otimes$ が 1 であるため、$\boxtimes$ は関手です。方程式 @eq:mnct-lax-assoc および @eq:mnct-lax-unit も、右側に同型写像を持つ $F(\alpha) = \dots$、$F(\lambda) = \dots$、および $F(\rho) = \dots$ の形式を持ちます。したがって、$\alpha$、$\lambda$、$\rho$ を $\mathcal{C}$ で修正します。右側のすべてのマップは自然であり、$F$ は忠実であるため、これらは自然です。また、$F$ は完全に忠実であるため (@lem:eqv-reflect)、これらは同型写像です。

五角形と三角形を確認しなければなりません。 $\mathcal{C}$ のオブジェクトの各ブラケット $P$ に対して、マップ $\varphi$ および $\varphi_0$ は、$\mathcal{D}$ から $F(P)$ の画像の同じブラケットから同型 $\varphi_P$ を構築します。たとえば、$P = (A \boxtimes B) \boxtimes C$ の場合は $\varphi_P = \varphi_{A \boxtimes B, C} \circ (\varphi_{A, B} \otimes 1)$ です。 $e \colon P \to Q$ を $\mathcal{C}$ の五角形のエッジとし、$e'$ を $\mathcal{D}$ の同じエッジとします。それから
$$ F(e) \circ \varphi_P = \varphi_Q \circ e' . $$
$e = \alpha_{A, B, C}$ の場合、これは $\alpha$ の定義です。 $e = \alpha_{A \boxtimes B, C, D}$ では、マップ $\varphi_{A, B}$ の $\mathcal{D}$ の $\alpha$ の自然性も使用し、インデックスとして積を使用して他の 2 つのエッジにも同様に使用します。 $e = \alpha_{A, B, C} \boxtimes 1$ と $e = 1 \boxtimes \alpha_{B, C, D}$ については、$\varphi$ の自然性を使用します。したがって、$\mathcal{C}$ の五角形の 2 つのルート $r$ と $s$ は、$F(r) \circ \varphi_P = \varphi_Q \circ r'$ と $F(s) \circ \varphi_P = \varphi_Q \circ s'$ を満たします。 $\mathcal{D}$には$r' = s'$があります。 $\varphi_P$ は同型であり、$F$ は忠実なので、$r = s$ になります。三角形も同様に続きます。
:::

::: example ex:mnct-transport (2 つの骸骨)
1. *順序付けされた基底からの行列。* $F \colon \mathrm{Mat}_K \to \mathsf{Vect}_K$ を関手 $n \mapsto K^n$ とし、基底を $e_0, \dots, e_{n-1}$ とします。 $m \boxtimes n = mn$を選択し、
$$ \varphi_{m, n} \colon K^m \otimes K^n \to K^{mn} , \qquad e_i \otimes e_k \mapsto e_{in + k} . $$
クロネッカー製品のご注文です。したがって、$A \boxtimes B$ は行列のクロネッカー積であり、アソシエータは同じベクトルである $e_{(in + k)p + l}$ を $e_{i(np) + (kp + l)}$ に送信します。転送される構造は、@sec:mnct-examples のテーブルの厳密なものです。 $e_i \otimes e_k \mapsto e_{i + km}$ を使用して列ごとにペアを並べると、$A \boxtimes B$ の代わりに $B \boxtimes A$ が得られますが、これも厳密です。
2. *有限集合。* 集合 $[n] = \{0, \dots, n - 1\}$ は、有限集合の圏の骨格を形成します。 $[m] \boxtimes [n] = [mn]$ と全単射 $(i, k) \mapsto in + k$ を使用すると、$f \colon [m] \to [m']$ および $g \colon [n] \to [n']$ の $(f \boxtimes g)(in + k) = f(i) n' + g(k)$ を含むスケルトン上にモノイド構造が得られます。アソシエーターが再びアイデンティティになります。
:::

どちらの例でも、$\varphi$ を適切に選択すると、厳密な構造が得られます。スケルトンでは、これは常に可能であるとは限りません。次のセクションには、第 2 章で証明されているように、$1 \neq -1$ が $K$ の場合には厳密な選択肢がないカテゴリがあります。

::: check chk:mnct-equivalence
1. @thm:mnct-adjointでは$L$を強くしましょう。 $R$は強くないといけないのでしょうか？例を挙げてみましょう。
2. $F \colon \mathcal{C} \to \mathcal{D}$ を準逆 $G$ とのモノイド同値とする。関手 $G$ がモノイド同値であることを示します。
3. @ex:mnct-transport のパート 2 では、$0$ と $1$ を交換するマップ $f \colon [2] \to [2]$ の $f \boxtimes 1_{[2]}$ を計算します。
:::
