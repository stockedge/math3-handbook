---
title: 厳格化
---

厳密なカテゴリ $\mathcal{E}(\mathcal{C})$ と、それに入る関手の候補 $A \mapsto A \otimes -$ があります。モノイド $M$ の場合、写像 $a \mapsto L_a$ は同型写像でした。ここで何が得られるでしょうか？

## 定理

::: theorem thm:mlch-strictification (厳格化)
$\mathcal{C}$ をモノイダル圏とする。オブジェクト $A$ と射 $f \colon A \to B$ については、
$$ \Lambda(A) = (A \otimes - , \, \alpha_{A, -, -}) , \qquad \Lambda(f)_X = f \otimes 1_X . $$
$X$ で提供されたマップ $\varphi_{A, B} \colon \Lambda(A) \otimes \Lambda(B) \to \Lambda(A \otimes B)$ および $\varphi_0 \colon 1 \to \Lambda(I)$ を使用
$$ (\varphi_{A, B})_X = \alpha_{A, B, X}^{-1} , \qquad (\varphi_0)_X = \lambda_X^{-1} , $$ {#eq:mlch-ラムダ構造}
$\Lambda \colon \mathcal{C} \to \mathcal{E}(\mathcal{C})$ はモノイド等価です。特に、各モノイド カテゴリは厳密なカテゴリとモノイド的に等価です。
:::

証明の計画には 4 つのステップがあります。

1. $\Lambda(A)$ は、五角形とケリーの定理によるモジュール エンド関手です。
2. $\varphi$ および $\varphi_0$ は $\mathcal{E}(\mathcal{C})$ の射であり、モノイド関手の規則を満たします。
3. $\mathcal{E}(\mathcal{C})$ の射は $I$ の値によって固定されるため、$\Lambda$ は完全で忠実です。
4. 各 $(F, \gamma)$ は $\Lambda(F(I))$ と同形です。

@fig:mlch-strictify はステップ 3 と 4 のアイデアを示しています。$I$ の値は $\mathcal{C}$ に戻ります。

::: figure fig:mlch-strictify {fig=f14-mlch-strictify width=0.95}
関手の二乗としての証明、および 1 つのオブジェクト $A$ に対する同じ二乗。上部の関手 $\Lambda$ は、左からの $A$ による乗算に $A$ を送信します。左側の矢印は ID で、右側の矢印は $I$ の値を取得します。正方形は同型 $\rho_A \colon A \otimes I \to A$ まで可換です。
:::

::: proof
*ステップ 1.* $F = A \otimes -$ および $\gamma_{X, Y} = \alpha_{A, X, Y}$ の場合、ルール @eq:mlch-module-pentagon は次のとおりです。
$$ (1_A \otimes \alpha_{X, Y, Z}) \circ \alpha_{A, X \otimes Y, Z} \circ (\alpha_{A, X, Y} \otimes 1_Z) = \alpha_{A, X, Y \otimes Z} \circ \alpha_{A \otimes X, Y, Z} , $$
$A$、$X$、$Y$、$Z$の場合は五角形。ルール @eq:mlch-module-unit は、@thm:mnct-kelly の 2 番目の方程式である $(1_A \otimes \rho_X) \circ \alpha_{A, X, I} = \rho_{A \otimes X}$ です。 $f \colon A \to B$ の場合、ルール @eq:mlch-module-morphism は $(f \otimes 1_{X \otimes Y}) \circ \alpha_{A, X, Y} = \alpha_{B, X, Y} \circ ((f \otimes 1_X) \otimes 1_Y)$ であり、$\alpha$ の自然性です。したがって、$\Lambda$ は $\mathcal{E}(\mathcal{C})$ への関手です。

*ステップ 2.* 逆マップ $\psi_{A, B} = \varphi_{A, B}^{-1}$ および $\psi_0 = \varphi_0^{-1}$ を使用します。
$$ (\psi_{A, B})_X = \alpha_{A, B, X} \colon (A \otimes B) \otimes X \to A \otimes (B \otimes X) , \qquad (\psi_0)_X = \lambda_X \colon I \otimes X \to X . $$
$X$ では自然であり、$A$ および $B$ では $\psi_{A, B}$ が自然です。 $\mathcal{E}(\mathcal{C})$の射なのでしょうか？ @eq:mlch-module-product により、オブジェクト $\Lambda(A) \otimes \Lambda(B)$ は構造マップ $(1_A \otimes \alpha_{B, X, Y}) \circ \alpha_{A, B \otimes X, Y}$ を持ちます。したがって、$\psi_{A, B}$ に対するルール @eq:mlch-module-morphism は次のようになります。
$$ \alpha_{A, B, X \otimes Y} \circ \alpha_{A \otimes B, X, Y} = (1_A \otimes \alpha_{B, X, Y}) \circ \alpha_{A, B \otimes X, Y} \circ (\alpha_{A, B, X} \otimes 1_Y) , $$
$A$、$B$、$X$、$Y$の場合は五角形。 $\psi_0$ のルールは、@thm:mnct-kelly の最初の方程式である $\lambda_{X \otimes Y} \circ \alpha_{I, X, Y} = \lambda_X \otimes 1_Y$ です。

次に、@def:mcc-monoidal-functor の方程式を確認します。それらのすべてのマップは同型写像であり、$\mathcal{E}(\mathcal{C})$ は厳密であるため、両側で逆をとることができます。最初の方程式は次のようになります。
$$ (\psi_{A, B} \otimes 1) \circ \psi_{A \otimes B, C} = (1 \otimes \psi_{B, C}) \circ \psi_{A, B \otimes C} \circ \Lambda(\alpha_{A, B, C}) . $$
@prop:mlch-endofunctors-strict の $\theta \otimes \kappa$ の式により、$X$ では、係数 $\psi_{A, B} \otimes 1$ は $\alpha_{A, B, C \otimes X}$ となり、$1 \otimes \psi_{B, C}$ は $1_A \otimes \alpha_{B, C, X}$ となります。したがって、$X$ の方程式は次のようになります。
$$ \alpha_{A, B, C \otimes X} \circ \alpha_{A \otimes B, C, X} = (1_A \otimes \alpha_{B, C, X}) \circ \alpha_{A, B \otimes C, X} \circ (\alpha_{A, B, C} \otimes 1_X) , $$
$A$、$B$、$C$、$X$の場合は五角形。このユニットの 2 つの方程式は、$(\psi_0 \otimes 1) \circ \psi_{I, A} = \Lambda(\lambda_A)$ と $(1 \otimes \psi_0) \circ \psi_{A, I} = \Lambda(\rho_A)$ になります。 $X$ では、
$$ \lambda_{A \otimes X} \circ \alpha_{I, A, X} = \lambda_A \otimes 1_X , \qquad (1_A \otimes \lambda_X) \circ \alpha_{A, I, X} = \rho_A \otimes 1_X . $$
1 つ目は @thm:mnct-kelly の方程式で、2 つ目は三角形です。したがって、$(\Lambda, \varphi, \varphi_0)$ は強力なモノイド関手です。

*ステップ 3.* $f, g \colon A \to B$ を $\Lambda(f) = \Lambda(g)$ にします。次に$f \otimes 1_I = g \otimes 1_I$。 $\rho$ の自然性は $f \circ \rho_A = \rho_B \circ (f \otimes 1_I)$ と言い、$\rho_A$ は同型です。したがって、$f = g$、および $\Lambda$ は忠実です。ここで、$\theta \colon \Lambda(A) \to \Lambda(B)$ を $\mathcal{E}(\mathcal{C})$ の射とします。 $f = \rho_B \circ \theta_I \circ \rho_A^{-1}$を入れてください。 $\rho$の自然性により、再び$\rho_B \circ (f \otimes 1_I) = f \circ \rho_A = \rho_B \circ \theta_I$。したがって、$\Lambda(f)$ と $\theta$ は、$I$ で同じ値になります。 @lem:mlch-value ではそれらは等しく、$\Lambda$ はフルです。

*ステップ 4.* $(F, \gamma)$ をモジュールエンド関手にします。私たちは次のように主張します
$$ \tau_Y = F(\lambda_Y) \circ \gamma_{I, Y} \colon F(I) \otimes Y \to F(I \otimes Y) \to F(Y) $$
は同型写像 $\Lambda(F(I)) \to (F, \gamma)$ です。これは自然な同型写像であり、@eq:mlch-module-morphism が成り立ちます。
$$ \begin{aligned} \tau_{X \otimes Y} \circ \alpha_{F(I), X, Y} &= F(\lambda_{X \otimes Y}) \circ \gamma_{I, X \otimes Y} \circ \alpha_{F(I), X, Y} \\ &= F(\lambda_{X \otimes Y} \circ \alpha_{I, X, Y}) \circ \gamma_{I \otimes X, Y} \circ (\gamma_{I, X} \otimes 1_Y) \\ &= F(\lambda_X \otimes 1_Y) \circ \gamma_{I \otimes X, Y} \circ (\gamma_{I, X} \otimes 1_Y) \\ &= \gamma_{X, Y} \circ ((F(\lambda_X) \circ \gamma_{I, X}) \otimes 1_Y) = \gamma_{X, Y} \circ (\tau_X \otimes 1_Y) . \end{aligned} $$
手順は、$I$、$X$、$Y$ の場合は @eq:mlch-module-pentagon、次に @thm:mnct-kelly の最初の方程式、次に $\lambda_X$ の場合の $\gamma$ の自然性です。

ステップ 3 と 4 および @thm:eqv-criterion により、$\Lambda$ はカテゴリの同等となります。
:::

厳密なモノイド カテゴリと $\mathcal{C}$ のモノイド等価性は、$\mathcal{C}$ の **厳密化** です。 @thm:mnct-equivalence により、$\mathcal{C}$ に戻るモノイド等価性も存在します。

*サイズ。* $\mathcal{C}$ が大きい場合、その関手はクラスの要素ではありません。次に、オブジェクトの有限シーケンスごとに 1 つずつ、積 $\Lambda(A_1) \otimes \dots \otimes \Lambda(A_n)$ と $n \ge 0$ だけを保持します。これらは $\otimes$ の下で閉じられており、ユニットが含まれており、ステップ 1 ～ 4 が当てはまります。 @sec:mlch-coherence では、定理を小カテゴリ $\mathcal{F}(S)$ にのみ適用します。

## 2 つの制限

空間については、はるかに小さい厳密なモデルがあります。

::: example ex:mlch-matrices (厳密なモデルとしての行列)
$K$ をフィールドとします。カテゴリ $\mathrm{Mat}_K$ にはオブジェクト $0, 1, 2, \dots$ があり、射 $m \to n$ は $n \times m$ 行列です。関手 $n \mapsto K^n$ は、有限次元空間 (@thm:eqv-mat-vect) と等価です。クロネッカー積では、$\mathrm{Mat}_K$ は厳密なモノイドです。地図
$$ K^m \otimes K^n \to K^{mn} , \qquad e_i \otimes e_k \mapsto e_{in + k} \qquad (0 \le i < m, \; 0 \le k < n) $$
関手を強いモノイダルにします。 3 つの因子の場合、$K^m \otimes K^n \otimes K^p$ の基底ベクトル $e_i \otimes e_k \otimes e_l$ に番号を付ける 2 つの方法により、$(in + k)p + l$ と $i(np) + (kp + l)$ に同じ番号が与えられます。
:::

このモデルでは、同型空間の各クラスに 1 つのオブジェクト (番号 $n$) があります。次の例では、厳密化では異なる同型オブジェクトを保持する必要があります。

::: example ex:mlch-graded-strict (コサイクルによる傾斜空間の厳格化)
$\omega$ を $G$ および $\mathcal{C} = \mathsf{Vect}_K(G, \omega)$ の正規化された 3 共サイクルとする。オブジェクト $K_a$、つまり $a$ の $K$ の 1 つのコピーを調べます。関手 $\Lambda(K_a) = K_a \otimes -$ は次数を $a$ だけシフトし、その $\gamma$ は次数 $x$ および $y$ のベクトルの $\omega(a, x, y)$ を乗算します。 @eq:mlch-module-product により、積 $\Lambda(K_a) \otimes \Lambda(K_b)$ は $ab$ だけシフトされ、その $\gamma$ は で乗算されます。
$$ \omega(b, x, y) \, \omega(a, bx, y) . $$
オブジェクト $\Lambda(K_{ab})$ も $ab$ だけシフトしますが、$\omega(ab, x, y)$ となります。この 2 つは、スカラー $\omega(a, b, x)$ の次数 $x$ で同型ですが、一般にこれらは等しくありません。

$G = \mathbb{Z}/2$ と @prop:mnct-z2 の符号を取ると、$\omega(a, b, c) = (-1)^{abc}$ になります。 $K_1 \otimes (K_1 \otimes V)$ と $V$ をスペースとして識別します。この場合、$\Lambda(K_1) \otimes \Lambda(K_1)$ は $\gamma = (-1)^{xy + (1 + x)y} = (-1)^y$ との恒等関手になります。ユニット オブジェクトは、$\gamma = 1$ の恒等関手です。スカラー $\theta_x = \omega(1, 1, x) = (-1)^x$ は、$\theta_{x + y} = (-1)^y \, \theta_x$ 以来、それらの間に同型 $\theta$ を与えます。厳密なカテゴリのアソシエータはアイデンティティです。標識はどこへ行ったのでしょうか？ $T = \Lambda(K_1)$ については $T \otimes T \otimes T$ を見てください。 $\theta$ を最初の 2 つの要素または最後の 2 つの要素に適用できます。射の積の公式により、$T$ へのこれら 2 つのマップは、次数 $x$ で $\theta_{1 + x} = (-1)^{1 + x}$ および $\theta_x = (-1)^x$ になります。 $-1$によって異なります。
:::

厳密化により、符号は連想子から同型の選択に移されました。 @prop:mlch-skeletal は削除できないことを示します。

::: check chk:mlch-strictification
1. 証明では三角形がどこで使用されますか?
2. $\mathcal{C}$ を厳密にしましょう。 $\Lambda \colon \mathcal{C} \to \mathcal{E}(\mathcal{C})$ は厳密な関手ですか?それは圏の同型ですか?
3. @thm:mlch-strictification は、恒等射のみを持つモノイダル圏として見られるモノイド $M$ について何を示していますか?
:::
