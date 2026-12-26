---
title: ファンクターと変換
---

表現からベクトル空間への忘却関手はテンソル積を保持します。ベクトル空間から集合への忘却関手はそうではありません。テンソルはペアではありません。ただし、各ペア $(v, w)$ はテンソル $v \otimes w$ を与えます。多くの場合、このような一方向のマップで十分です。

## 緩く、滑らかで、強い

@def:mcc-monoidal-functor を思い出します。緩いモノイド関手 $(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ には、自然変換 $\varphi_{A, B} \colon F(A) \otimes F(B) \to F(A \otimes B)$ と射 $\varphi_0 \colon I \to F(I)$ があります。
$$ F(\alpha_{A, B, C}) \circ \varphi_{A \otimes B, C} \circ (\varphi_{A, B} \otimes 1) = \varphi_{A, B \otimes C} \circ (1 \otimes \varphi_{B, C}) \circ \alpha_{F(A), F(B), F(C)} , $$ {#eq:mnct-lax-assoc}
$$ F(\lambda_A) \circ \varphi_{I, A} \circ (\varphi_0 \otimes 1) = \lambda_{F(A)} , \qquad F(\rho_A) \circ \varphi_{A, I} \circ (1 \otimes \varphi_0) = \rho_{F(A)} . $$ {#eq:mnct-lax-unit}
@fig:mnct-lax がそれらを示します。 $\varphi_0$ とすべての $\varphi_{A, B}$ が同型である場合、関手は強いモノイドであり、これを *モノイド関手* と呼びます。緩いものに対してこの言葉を使っている本もあります。

::: figure fig:mnct-lax {fig=f14-mnct-lax width=0.95}
緩やかなモノイド関手 $F$ の方程式。 $F(A)$ の場合は $FA$、$A \otimes B$ の場合は $AB$ と書かれます。左: 3 つの要素。 $(FA \, FB) FC$ から $F(A(BC))$ までの 2 つのルートは一致します。右：ユニット。 $F(IA)$を通るルートは$FA$のユニットマップを与えます。 oplax 関手には、反対方向の矢印 $\varphi$ および $\varphi_0$ があります。
:::

::: definition def:mnct-oplax (Oplax モノイド関数)
$\mathcal{C}$ と $\mathcal{D}$ をモノイド カテゴリとします。 **oplax モノイド関手** $(F, \psi, \psi_0) \colon \mathcal{C} \to \mathcal{D}$ は、自然変換 $\psi_{A, B} \colon F(A \otimes B) \to F(A) \otimes F(B)$ と射 $\psi_0 \colon F(I) \to I$ を持つ関手 $F$ です。
$$ \alpha_{F(A), F(B), F(C)} \circ (\psi_{A, B} \otimes 1) \circ \psi_{A \otimes B, C} = (1 \otimes \psi_{B, C}) \circ \psi_{A, B \otimes C} \circ F(\alpha_{A, B, C}) , $$ {#eq:mnct-oplax-assoc}
$$ \lambda_{F(A)} \circ (\psi_0 \otimes 1) \circ \psi_{I, A} = F(\lambda_A) , \qquad \rho_{F(A)} \circ (1 \otimes \psi_0) \circ \psi_{A, I} = F(\rho_A) . $$ {#eq:mnct-oplax-unit}
:::

モノイド カテゴリの反対のカテゴリ $\mathcal{C}^{\mathrm{op}}$ は、同じ積と逆マップ $\alpha^{-1}$、$\lambda^{-1}$、および $\rho^{-1}$ を持つモノイドです。 oplax 関手 $\mathcal{C} \to \mathcal{D}$ は lax functor $\mathcal{C}^{\mathrm{op}} \to \mathcal{D}^{\mathrm{op}}$ と同じです。したがって、lax 関手に関する各ステートメントは、oplax 関手に関するステートメントを与えます。 $\varphi$ と $\varphi_0$ が同型である場合、$(F, \varphi^{-1}, \varphi_0^{-1})$ が oplax であれば、$(F, \varphi, \varphi_0)$ は正確に lax になります。

::: example ex:mnct-functors (4 つの関手)
1. *表現。* 忘却関手 $\operatorname{Rep}_K(G) \to \mathsf{Vect}_K$ は単値です。ここで、$\varphi$ と $\varphi_0$ は ID です。次数を忘れた関手 $\mathsf{Vect}_K(G) \to \mathsf{Vect}_K$ も同様に単関数です。
2. *冪集合。* $P(X)$ を $X$ のサブセットのセットとし、$f \colon X \to Y$ の場合は $P(f)(S) = f(S)$ とします。 $\varphi(S, T) = S \times T$ と $\varphi_0(\ast) = \{\ast\}$ では、これは $(\mathsf{Set}, \times, 1)$ からそれ自体への緩い関手です。 $P(1)$ には 2 つの要素があり、$1$ には 1 つの要素 (@exr:mnct-power-set) があるため、他のマップでは強力になることはできません。
3. *自由なベクトル空間。* 関手 $X \mapsto K^{(X)}$ は、@prop:mcc-free-strong により、$(\mathsf{Set}, \times, 1)$ から $(\mathsf{Vect}_K, \otimes, K)$ までの単イドです。こちらは$\varphi(e_x \otimes e_y) = e_{(x, y)}$。
4. *デュアル スペース。* デュアル スペースは矢印を反転するため、$\mathsf{Vect}_K^{\mathrm{op}}$ から $\mathsf{Vect}_K$ への関手 $V \mapsto V^*$ になります。緩いです
$$ \varphi \colon V^* \otimes W^* \to (V \otimes W)^* , \qquad \varphi(f \otimes g)(v \otimes w) = f(v) g(w) , $$
そして、同型 $\varphi_0 \colon K \to K^*$ を使用すると、$c$ を $c$ で乗算することができます。有限次元空間では、$\varphi$ は双対基底の積を双対基底に送信するため、同型写像です。 $V = W = K^{(\mathbb{N})}$ の場合、これは全射的ではありません。 $i = j$ および $0$ の場合は $\beta(e_i \otimes e_j) = 1$ を伴う線形形式 $\beta$ は、行列が有限ランクを持たないため、形式 $f \otimes g$ の有限和ではありません。
:::

*注意。* 「$F$ は単値である」は $F$ のプロパティではありません。マップ $\varphi$ と $\varphi_0$ はデータであり、1 つの関手が複数を持つことができます。 $\mathsf{Vect}_K$ の単位関数と $K$ の要素 $c \neq 0$ を取得します。次に、$\varphi_{V, W} = c$ と $\varphi_0 = c^{-1}$ は、どちらも乗算として、@eq:mnct-lax-assoc (各辺に係数 $c^2$ がある) と、@eq:mnct-lax-unit (係数が相殺される) を満たします。

## 複合材料

::: proposition prop:mnct-compose (モノイド関手の合成)
$(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ と $(G, \gamma, \gamma_0) \colon \mathcal{D} \to \mathcal{E}$ を緩いモノイド関手とします。次に、$G \circ F$ は緩いモノイドです。
$$ \chi_{A, B} = G(\varphi_{A, B}) \circ \gamma_{F(A), F(B)} , \qquad \chi_0 = G(\varphi_0) \circ \gamma_0 . $$
$F$ と $G$ が強いなら、$G \circ F$ も強いです。 $(F, \psi, \psi_0)$ と $(G, \psi', \psi'_0)$ が oplax の場合、$G \circ F$ は $\psi'_{F(A), F(B)} \circ G(\psi_{A, B})$ と $\psi'_0 \circ G(\psi_0)$ とともに oplax になります。
:::

::: proof
ファミリ $\chi$ は、自然な変換の複合体として自然です。 3 つの要素については、$\alpha_{F(A), F(B), F(C)}$ の場合は $\alpha'$、$\alpha_{GF(A), GF(B), GF(C)}$ の場合は $\alpha''$ と書きます。 $\varphi_{A, B}$ および $1_{F(C)}$ に対する $\gamma$ の自然性により、$G(\varphi_{A, B}) \otimes 1$ を $\gamma$ の左側に移動できます。
$$ \begin{aligned} GF(\alpha) \circ \chi_{A \otimes B, C} \circ (\chi_{A, B} \otimes 1) &= G\bigl( F(\alpha) \circ \varphi_{A \otimes B, C} \circ (\varphi_{A, B} \otimes 1) \bigr) \circ \gamma_{F(A) \otimes F(B), F(C)} \circ (\gamma_{F(A), F(B)} \otimes 1) \\ &= G\bigl( \varphi_{A, B \otimes C} \circ (1 \otimes \varphi_{B, C}) \bigr) \circ G(\alpha') \circ \gamma_{F(A) \otimes F(B), F(C)} \circ (\gamma_{F(A), F(B)} \otimes 1) \\ &= G\bigl( \varphi_{A, B \otimes C} \circ (1 \otimes \varphi_{B, C}) \bigr) \circ \gamma_{F(A), F(B) \otimes F(C)} \circ (1 \otimes \gamma_{F(B), F(C)}) \circ \alpha'' \\ &= \chi_{A, B \otimes C} \circ (1 \otimes \chi_{B, C}) \circ \alpha'' . \end{aligned} $$
2 番目のステップは $F$ の @eq:mnct-lax-assoc で、3 番目のステップは $G$ の同じ式で、最後は $1$ と $\varphi_{B, C}$ の $\gamma$ の自然性です。ユニットの場合、$\varphi_0$ の場合は $\gamma$、$F$ の場合は @eq:mnct-lax-unit、$G$ の場合は次のようになります。
$$ GF(\lambda_A) \circ \chi_{I, A} \circ (\chi_0 \otimes 1) = G\bigl( F(\lambda_A) \circ \varphi_{I, A} \circ (\varphi_0 \otimes 1) \bigr) \circ \gamma_{I, F(A)} \circ (\gamma_0 \otimes 1) = G(\lambda_{F(A)}) \circ \gamma_{I, F(A)} \circ (\gamma_0 \otimes 1) = \lambda_{GF(A)} . $$
$\rho$ の方程式は、係数を交換しても同じです。すべてのマップが同型である場合、$\chi$ と $\chi_0$ も同様です。 oplax ケースは、反対のカテゴリの緩いケースです。
:::

## オブジェクトの点

集合$X$の要素は写像$1 \to X$であり、$V$のベクトルは線形写像$K \to V$である。各モノイダル圏では、射 $I \to A$ を $A$ の点と呼びます。

::: proposition prop:mnct-points (点は緩いモノイド関手を形成します)
$\mathcal{C}$ を局所的に小さいモノイダル圏とする。関手 $\operatorname{Hom}(I, -) \colon \mathcal{C} \to \mathsf{Set}$ は、集合の積に対して緩いモノイドです。
$$ \varphi_{A, B}(x, y) = (x \otimes y) \circ \lambda_I^{-1} \colon I \to I \otimes I \to A \otimes B , \qquad \varphi_0(\ast) = 1_I . $$
:::

::: proof
自然性は交換法則です: $(f \otimes g) \circ (x \otimes y) = (f \circ x) \otimes (g \circ y)$。 $x \colon I \to A$、$y \colon I \to B$、$z \colon I \to C$とします。 @eq:mnct-lax-assoc の一方が $((x, y), z)$ を送信します
$$ \alpha_{A, B, C} \circ ((x \otimes y) \otimes z) \circ (\lambda_I^{-1} \otimes 1_I) \circ \lambda_I^{-1} = (x \otimes (y \otimes z)) \circ \alpha_{I, I, I} \circ (\lambda_I^{-1} \otimes 1_I) \circ \lambda_I^{-1} , $$
そして反対側はそれを $(x \otimes (y \otimes z)) \circ (1_I \otimes \lambda_I^{-1}) \circ \lambda_I^{-1}$ に送信します。三角形と $\rho_I = \lambda_I$ により、$(1_I \otimes \lambda_I) \circ \alpha_{I, I, I} = \lambda_I \otimes 1_I$ が得られます。つまり、$\alpha_{I, I, I} \circ (\lambda_I^{-1} \otimes 1_I) = 1_I \otimes \lambda_I^{-1}$、そして双方が同意します。ユニットとしては、$\lambda$の自然さによる$\lambda_A \circ (1_I \otimes y) \circ \lambda_I^{-1} = y$。同様に$\rho_A \circ (x \otimes 1_I) \circ \rho_I^{-1} = x$、そして再び$\rho_I = \lambda_I$。
:::

$K$ 空間の場合、これは $\varphi(v, w) = v \otimes w$ で設定する忘却関手です。表現の場合、$V$ の点は不変ベクトルであり、すべての $g$ に対して $gv = v$ を持つものです。この命題は、$v$ と $w$ が不変である場合、$v \otimes w$ は不変であると述べています。

## 変換

::: definition def:mnct-monoidal-transformation (モノイド自然変換)
$(F, \varphi, \varphi_0)$ と $(G, \gamma, \gamma_0)$ を $\mathcal{C}$ から $\mathcal{D}$ までの緩いモノイド関手とする。 **モノイド自然変換** $\theta \colon F \Rightarrow G$ は次の自然変換です。
$$ \theta_{A \otimes B} \circ \varphi_{A, B} = \gamma_{A, B} \circ (\theta_A \otimes \theta_B) , \qquad \theta_I \circ \varphi_0 = \gamma_0 $$ {#eq:mnct-transformation}
すべてのオブジェクト $A$ および $B$。
:::

2 つのモノイド自然変換の合成はモノイドであり、各 $\theta_A$ が同型である場合、$\theta^{-1}$ はモノイドです。最初のステートメントでは、一方に @eq:mnct-transformation を使用し、次にもう一方に @eq:mnct-transformation を使用します。 2 番目の場合は、@eq:mnct-transformation を $\theta_{A \otimes B}^{-1}$ および $\theta_A^{-1} \otimes \theta_B^{-1}$ で構成します。

::: example ex:mnct-transformations (2 つの変換)
1. マップ $X \to P(X)$、$x \mapsto \{x\}$ は、$\{x\} \times \{y\} = \{(x, y)\}$ 以降、恒等関手からべき集合関手へのモノイド自然変換を形成します。
2. 注意のように、$F$ を $\varphi = c$ および $\varphi_0 = c^{-1}$ を持つ $\mathsf{Vect}_K$ の恒等関手とし、$G$ を恒等マップを持つ恒等関手とします。 $t \in K$ を掛けると、自然な変換 $F \Rightarrow G$ になります。方程式 @eq:mnct-transformation は $tc = t^2$ および $t c^{-1} = 1$ となります。したがって、$t = c$ が唯一の解決策です。 $c \neq 0$ 以来、これは同型写像です。したがって、注意の構造は $c$ ごとに異なりますが、それらはすべて $G$ と同形です。
:::

::: check chk:mnct-functors
1. 有限次元 $K$ 空間上の関手 $F(V) = V \oplus V$ には、$\dim V = m$ および $\dim W = n$ に対して、次元 $4mn$ の $F(V) \otimes F(W)$ と次元 $2mn$ の $F(V \otimes W)$ があります。 $F$ は一部の $\varphi$ にとって強いモノイドですか?一部の$\varphi$は緩いのでしょうか？
2. $G$ グレード空間のポイントは何ですか?
3. 自由ベクトル空間関手 $F$ および忘却関手 $U$ については、要素のペアの複合 $U \circ F$ に対して $\chi_{X, Y}$ を記述します。
:::
