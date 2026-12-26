---
title: コヒーレンス関数とモノイド関数
---

このセクションでは、Mac Lane のコヒーレンス定理について説明します。モノイダル圏では、アソシエーターとユニテーターから構築されたすべての図が交換されます。次に、モノイド構造を維持する関手を定義します。

## コヒーレンス定理

4 つのオブジェクトには 5 つのブラケット、五角形の 5 つの角があり、$n + 1$ オブジェクトにはカタルーニャ語番号 $\frac{1}{n + 1} \binom{2n}{n}$ があります。 2 つの括弧の間には、アソシエーターとユニターの複合体が多数存在します。コヒーレンス定理は、五角形と三角形はすべて一致するというものです。

それを言うと、変数 $x_1, x_2, \dots$ を修正します。単語は、変数と定数 $I$ から $\otimes$ によって構築された式です ($(x_1 \otimes I) \otimes (x_2 \otimes x_3)$ など)。 2 つの単語間の形式射は、$\otimes$ が恒等式と、$\alpha$、$\lambda$、$\rho$ およびその逆のコンポーネントから構築する射の複合体です。モノイダル圏 $\mathcal{C}$ では、変数のオブジェクトを選択すると、各単語がオブジェクトに変わり、各形式射が $\mathcal{C}$ の射に変わります。

::: theorem thm:mcc-coherence (コヒーレンス定理)
$\mathcal{C}$ をモノイダル圏とする。 2 つのワード $W$ と $W'$、および変数の $\mathcal{C}$ のオブジェクトのそれぞれの選択について、$W$ から $W'$ までの任意の 2 つの形式射は、$\mathcal{C}$ の同じ射を与えます。さらに、$\mathcal{C}$ は、強力なモノイド関手 (@def:mcc-monoidal-functor) による厳密なモノイダル圏に相当します。
:::

::: lean thm:mcc-coherence
:::

これは **コヒーレンス定理** です。マクレーンは 1963 年に対称性 [@maclane1963natural] のバージョンとともにそれを証明し、ケリーは後に彼の公理の一部が他の公理に従うことを示しました。 $I$のない単語のアイデアを提供します。 $x_1 \otimes (x_2 \otimes (x_3 \otimes \cdots))$ の形式の単語を右括弧で囲んで呼び出します。その逆ではなく 1 つのアソシエーター $\alpha$ を適用するステップは、括弧を右に移動し、そのようなステップを有限数実行すると、各単語が右側の括弧で囲まれた単語に移動します。 $\otimes$ は関手であり、$\alpha$ は自然であるため、2 つの異なる最初のステップが単語の別々の部分に作用し、その後交換される可能性があります。それ以外の場合、それらは 4 つの要素で重複し、五角形がギャップを埋めます。最長パスの長さに関する帰納法により、$W$ から右括弧で囲まれた単語までのそのようなステップの任意の 2 つのパスが一致します。形式射 $W \to W'$ は、$W$ から右括弧で囲まれた単語までのパスと、その後に続く $W'$ からのパスの逆に等しくなります。この単位には、三角形と、五角形と三角形から派生する 2 つの方程式、$\lambda_{A \otimes B} \circ \alpha_{I, A, B} = \lambda_A \otimes 1_B$ および $\lambda_I = \rho_I$ が必要です。 @exr:mcc-coherence は最初の部分の詳細を求めます。

定理により、括弧なしで $A \otimes B \otimes C$ と記述し、$I \otimes A$ の場合は $A$ と記述できます。これは形式射法についてのみ語っています。2 つの異なる単語が同じオブジェクトを与える場合、アソシエータと恒等性を混合する図は交換する必要がありません。

## 五角形と三角形のセット

$(\mathsf{Set}, \times, 1)$ では、五角形の 5 つの角が入れ子になったペアのセットです。 @eq:mcc-pentagon の両側に沿って、$((A \times B) \times C) \times D$ の要素 $(((a, b), c), d)$ に従います。短いパスでは、$\alpha_{A \times B, C, D}$ が適用され、次に $\alpha_{A, B, C \times D}$ が適用されます。
$$ (((a, b), c), d) \mapsto ((a, b), (c, d)) \mapsto (a, (b, (c, d))) . $$
長いパスは、$\alpha_{A, B, C} \times 1_D$、次に $\alpha_{A, B \times C, D}$、次に $1_A \times \alpha_{B, C, D}$ を適用します。
$$ (((a, b), c), d) \mapsto ((a, (b, c)), d) \mapsto (a, ((b, c), d)) \mapsto (a, (b, (c, d))) . $$
どちらのパスも同じ要素を与えるため、五角形は往復します。 @fig:mcc-triangle も同様に三角形に従います。

::: figure fig:mcc-triangle {fig=f6-mcc-triangle width=0.9}
モノイダル圏の三角形、および $(\mathsf{Set}, \times, 1)$ の三角形。左: $(A \otimes I) \otimes B \to A \otimes B$ をマップするため、アソシエーター $\alpha_{A, I, B}$ とそれに続く $1_A \otimes \lambda_B$ は $\rho_A \otimes 1_B$ と等しくなります。右: プロダクトとポイント $1 = \{\ast\}$ を含む $\mathsf{Set}$ では、両方のパスが $((a, \ast), b)$ を $(a, b)$ に送信します。プログラムは、$A = \{0, 1\}$ および $B = \{0, 1, 2\}$ の 6 つの要素すべての三角形をチェックします。また、4 つのサイズ セット ($2$、$1$、$3$、および $2$) のすべての $12$ 要素上のアソシエーター $((a, b), c) \mapsto (a, (b, c))$ の五角形もチェックします。
:::

ベクトル空間の場合、パッケージは行列によって五角形をチェックします。

::: algorithm alg:mcc-pentagon (4 つのスペースの五角形)
1. $U$、$V$、$W$、および $X$ を、その次元で与えられる、選択した基数を持つ空間とする
2. $P = \alpha_{U, V, W \otimes X} \, \alpha_{U \otimes V, W, X}$させてください
3. $Q = (1_U \otimes \alpha_{V, W, X}) \, \alpha_{U, V \otimes W, X} \, (\alpha_{U, V, W} \otimes 1_X)$、$\otimes$ by @alg:mcc-kronecker
4. $P = Q$かどうかを返す
:::

::: lean alg:mcc-pentagon
:::

4 次元の積である $N$ の場合、3 つの行列積には $O(N^3)$ の演算コストがかかります。 @sec:mcc-monoidal によると、答えはすべての次元で「はい」であり、関数 `Pentagon` は、@fig:mcc-pentagon と @sec:mcc-braided の段階的空間についてこれを確認します。

```go file=examples/F6/monoidal/monoidal.go region=pentagon
uv, vw, wx := Tensor(u, v), Tensor(v, w), Tensor(w, x)
top := Mul(Assoc(u, v, wx), Assoc(uv, w, x))
bottom := Mul(Kron(Identity(u.Dim()), Assoc(v, w, x)),
    Mul(Assoc(u, vw, x), Kron(Assoc(u, v, w), Identity(x.Dim()))))
```

## モノイド関数

モノイダル カテゴリ間の関手は、積を射まで、同型まで、または正確に保つことができます。

::: definition def:mcc-monoidal-functor (モノイドファンクター)
$\mathcal{C}$ と $\mathcal{D}$ をモノイド カテゴリとします。 **緩やかなモノイド関手** $(F, \varphi, \varphi_0) \colon \mathcal{C} \to \mathcal{D}$ は、射 $\varphi_0 \colon I \to F(I)$ と自然変換 $\varphi_{A, B} \colon F(A) \otimes F(B) \to F(A \otimes B)$ を持つ関手 $F \colon \mathcal{C} \to \mathcal{D}$ です。
$$ F(\alpha_{A, B, C}) \circ \varphi_{A \otimes B, C} \circ (\varphi_{A, B} \otimes 1_{F(C)}) = \varphi_{A, B \otimes C} \circ (1_{F(A)} \otimes \varphi_{B, C}) \circ \alpha_{F(A), F(B), F(C)} , $$
$$ F(\lambda_A) \circ \varphi_{I, A} \circ (\varphi_0 \otimes 1_{F(A)}) = \lambda_{F(A)} , \qquad F(\rho_A) \circ \varphi_{A, I} \circ (1_{F(A)} \otimes \varphi_0) = \rho_{F(A)} $$
すべてのオブジェクト $A$、$B$、および $C$。 $\varphi_0$ と各 $\varphi_{A, B}$ が同型の場合は **強いモノイド関手** であり、恒等の場合は厳密です。 Mathlib や多くのテキストでは、強力なモノイド関数を **モノイド関数** と表記しており、これに従います。
:::

::: lean def:mcc-monoidal-functor
:::

3 つの例が続きます。

1. *忘れっぽい関手。* $U \colon \mathsf{Vect}_K \to \mathsf{Set}$ に線形構造を忘れさせます。 $\varphi(v, w) = v \otimes w$ と $\varphi_0(\ast) = 1$ では、$(\mathsf{Vect}_K, \otimes, K)$ から $(\mathsf{Set}, \times, 1)$ まで緩いモノイドです。最初の方程式の両辺は、$((u, v), w)$ から $u \otimes (v \otimes w)$ に送信されます。これは強くありません。$K^2 \otimes K^2$ のテンソル $e_1 \otimes e_1 + e_2 \otimes e_2$ は純粋なテンソルではないため、$\varphi$ の値ではありません。
2. *自由ベクトル空間。* 以下の @prop:mcc-free-strong によると、自由ベクトル空間関手は強力なモノイドです。
3. ※セット商品※ $(\mathsf{Set}, \times, 1)$からエンド関手$([\mathsf{Set}, \mathsf{Set}], \circ, 1_{\mathsf{Set}})$までの関手$M \mapsto M \times -$は強いモノイドです。セット $X$ のマップ $\varphi_{L, M}$ は $(l, (m, x)) \mapsto ((l, m), x)$、$X$ の $\varphi_0$ は $x \mapsto (\ast, x)$ です。最初の方程式の両辺は、$(l, (m, (n, x)))$ を $((l, (m, n)), x)$ に送信します。

::: proposition prop:mcc-free-strong (自由ベクトル空間は強いモノイダルです)
集合 $X$ の場合、$K^{(X)}$ を基底 $e_x$、$x \in X$ (@ex:fnt-free) を持つ自由ベクトル空間とします。線形マップ
$$ \varphi_{X, Y} \colon K^{(X)} \otimes K^{(Y)} \to K^{(X \times Y)} , \quad e_x \otimes e_y \mapsto e_{(x, y)} , \qquad \varphi_0 \colon K \to K^{(1)} , \quad c \mapsto c e_\ast , $$
$X \mapsto K^{(X)}$ を $(\mathsf{Set}, \times, 1)$ から $(\mathsf{Vect}_K, \otimes, K)$ までの強力なモノイド関手とします。
:::

::: proof
マップ $(u, v) \mapsto \sum_{x, y} u_x v_y e_{(x, y)}$ は双線形であるため、@thm:tp-universal により、$\varphi(e_x \otimes e_y) = e_{(x, y)}$ を伴う線形 $\varphi_{X, Y}$ が得られます。 $\psi(e_{(x, y)}) = e_x \otimes e_y$ を使用した線形マップ $\psi$ が基づいて定義されます。次に、$\varphi \psi$ は各 $e_{(x, y)}$ を修正し、$\psi \varphi$ は各 $e_x \otimes e_y$ を修正します。これらのテンソルは、$u \otimes v = \sum_{x, y} u_x v_y \, e_x \otimes e_y$ 以降、$K^{(X)} \otimes K^{(Y)}$ にまたがります。したがって、$\varphi$ は同型写像であり、$\varphi_0$ も同様です。

マップ $f \colon X \to X'$ と $g \colon Y \to Y'$ の場合、$\varphi \circ (K^{(f)} \otimes K^{(g)})$ と $K^{(f \times g)} \circ \varphi$ の両方が $e_x \otimes e_y$ を $e_{(f(x), g(y))}$ に送信するため、$\varphi$ は自然です。 @def:mcc-monoidal-functor の最初の方程式では、両側が $(e_x \otimes e_y) \otimes e_z$ を $e_{(x, (y, z))}$ に送信します。 2 番目では、双方が $c \otimes e_x$ を $c e_x$ に送信し、3 番目も同じです。これらのベクトルはソースにまたがるので、方程式が成り立ちます。
:::

::: lean prop:mcc-free-strong
:::

有限集合の場合、命題は次元方程式として $|X \times Y| = |X| \cdot |Y|$ を与えます。

::: check chk:mcc-coherence
1. 5 つのオブジェクトにはブラケットがいくつありますか?長いパスが通る$W \otimes X \otimes Y \otimes Z$の五角形の四隅を書きます。
2. ベクトル $(a \otimes c) \otimes b$ 上の $(\mathsf{Vect}_K, \otimes, K)$ の三角形を $c \in K$ で確認します。
3. 2 つの緩いモノイド関手の合成が緩いモノイドであることを示します。$\varphi$ は 2 つのマップ $\varphi$ の合成です。
:::
