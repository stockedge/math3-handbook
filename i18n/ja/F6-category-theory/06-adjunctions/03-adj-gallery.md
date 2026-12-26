---
title: 付属品のギャラリー
---

何を探すべきかがわかったら、付録が以前の巻のすべての部分に表示されます。このセクションでは、群、リング、空間、ベクトル空間、およびセットの例を収集します。それぞれに対して、ホーム集合の全単射を与え、多くの場合、単位と対単位を与えます。

## アーベル化

$G'$ をグループ $G$ の交換子サブグループとし、$\pi_G \colon G \to G/G'$ を商マップとします。 [[abelianization|abelianization]] $G^{\mathrm{ab}} = G/G'$ はアーベル関数であり、A3、@prop:hom-abelianization によって、$G$ からアーベル群への各準同型は、$\pi_G$ を通じて正確に 1 つの方法で因数分解されます。準同型 $f \colon G \to H$ は交換子を交換子に送信するため、$f^{\mathrm{ab}} \colon G^{\mathrm{ab}} \to H^{\mathrm{ab}}$ が誘導され、これによりアーベル化が関手 (@prop:fnt-abelianization-natural) になります。

::: proposition prop:adj-abelianization (アーベル化は左結合です)
$I \colon \mathsf{Ab} \to \mathsf{Grp}$ を含めます。次に、$(-)^{\mathrm{ab}} \dashv I$、全単射
$$ \mathsf{Ab}(G^{\mathrm{ab}}, A) \to \mathsf{Grp}(G, I(A)), \qquad h \mapsto h \circ \pi_G . $$
単位は $\pi_G \colon G \to G^{\mathrm{ab}}$ で、単位 $\varepsilon_A \colon A^{\mathrm{ab}} \to A$ は同型 $A/\{0\} \cong A$ です。
:::

::: proof
A3 のパート 3、@prop:hom-abelianization によると、商マップ $\pi_G$ は、$G$ から $I$ への普遍的な矢印です。したがって、@thm:adj-universal-arrows は、単位 $\pi$ を使用した左随伴結合を与えます。定理が構築する関手は、$h \circ \pi_G = \pi_H \circ f$ を持つ 1 つの準同型 $h$ に $f$ を送り、これは $f^{\mathrm{ab}}$ です。アーベル群 $A$ の場合、交換子部分群は自明です。 @thm:adj-unit-counit により、指数 $\varepsilon_A$ は $1_A$ の転置、つまり $A^{\mathrm{ab}} \to A$ と $\varepsilon_A \circ \pi_A = 1_A$ の準同型です。 $\pi_A$ は同型 $A \to A/\{0\}$ であるため、$\varepsilon_A$ はその逆です。
:::

::: lean prop:adj-abelianization
:::

たとえば、$S_3^{\mathrm{ab}} = S_3/A_3 \cong \mathbb{Z}/2$、記号です。したがって、$S_3$ からアーベル群 $A$ への準同型は $\mathbb{Z}/2 \to A$ となり、$A$ と $2a = 0$ の各要素 $a$ に 1 つずつ対応します。 @sec:adj-preserves が付属語を構成することで示されているように、$S$ の自由グループはアーベル化 $\mathbb{Z}^{(S)}$ を持ちます。

## グループリングとユニット

環 $R$ の場合、ユニットはグループ $R^{\times}$、[[ユニットのグループ|ユニットのグループ]] を形成し、環準同型によりユニットがユニットに送られます。したがって、$R \mapsto R^{\times}$ は関手 $\mathsf{Ring} \to \mathsf{Grp}$ です。左随伴詞があります。

$G$ をグループとします。群環 $\mathbb{Z}[G]$ は自由アーベル群 $\mathbb{Z}^{(G)}$ であり、$g \in G$ の基底 $e_g$ と積を持ちます。
$$ \Big(\sum_g a_g e_g\Big) \Big(\sum_h b_h e_h\Big) = \sum_{g, h} a_g b_h \, e_{gh} . $$
積は双線形であり、$G$ であるため連想的であり、$G$ の単位 $1$ に対する $e_1$ がその単位です。したがって、$\mathbb{Z}[G]$ はリングであり、$G$ がアーベルである場合にまさに可換です。各 $e_g$ は 1 つのユニットであり、その逆の $e_{g^{-1}}$ が付きます。 @exr:adj-group-ring は、環準同型 $\mathbb{Z}[G] \to R$ が群準同型 $G \to R^{\times}$ と同じであることを示し、したがって $\mathbb{Z}[G] \dashv (-)^{\times}$ になります。たとえば、$e_0$ が $\mathbb{Z}[\mathbb{Z}/n]$ の ID になるように、グループ $\mathbb{Z}/n$ を追加して書き込みます。 $\mathbb{Z}[\mathbb{Z}/n]$から可換環$R$への準同型は、$\mathbb{Z}/n$の生成器$1$の基底要素$e_1$のイメージ、$u^n = 1$を持つ要素$u \in R$です。 A4、@prop:pring-universalによる$\mathbb{Z}[x]/(x^n - 1)$から$R$への準同型は同じものです。したがって、2 つのリングは、$\mathsf{CRing}$ と $\mathbb{Z}[\mathbb{Z}/n] \cong \mathbb{Z}[x]/(x^n - 1)$ による @cor:yon-iso 上の同じ関手を表し、反対のカテゴリに適用されます。

## 離散的、忘れっぽい、無分別

忘却関手 $U \colon \mathsf{Top} \to \mathsf{Set}$ には左随伴体と右随伴体があります。セット $S$ の場合、$D(S)$ を [[離散トポロジー|離散トポロジー]] の $S$ とし、すべてのサブセットがオープンにし、$I(S)$ を $S$ とし、[[インディスクリート トポロジー|非離散トポロジー]] で $\varnothing$ と $S$ のみをオープンします。集合 $S \to T$ のマップは $D(S) \to D(T)$ としても $I(S) \to I(T)$ としても連続であるため、$D$ と $I$ は関手 $\mathsf{Set} \to \mathsf{Top}$ になります。

::: proposition prop:adj-discrete-indiscrete (離散空間と非離散空間)
付属品$D \dashv U \dashv I$があります。セット $S$ とスペース $X$ の場合、
$$ \mathsf{Top}(D(S), X) = \mathsf{Set}(S, U(X)) , \qquad \mathsf{Set}(U(X), S) = \mathsf{Top}(X, I(S)) , $$
ここで、両方の全単射がそれ自体にマップを送信します。
:::

::: proof
$f^{-1}(V)$ はすべての $V$ の $D(S)$ で開いているため、すべてのマップ $f \colon D(S) \to X$ は連続しています。 $g^{-1}(\varnothing) = \varnothing$ と $g^{-1}(S) = X$ が開いているため、すべてのマップ $g \colon X \to I(S)$ は連続しています。したがって、両方の方程式の両側は同じマップを保持します。全単射は恒等であるため、自然性によれば、連続マップ $u$ で構成してからトポロジーを忘れることは、最初に忘れてから $U(u)$ で構成することと同じです。 $U$ はマップを変更しないので、これは当てはまります。
:::

::: lean prop:adj-discrete-indiscrete
:::

$D \dashv U$ の単位は恒等図 $S \to U(D(S))$ であり、単位 $D(U(X)) \to X$ は離散トポロジから $X$ のトポロジまで連続する点の恒等図です。 $U \dashv I$ の場合、ユニットはアイデンティティ マップ $X \to I(U(X))$ であり、非離散トポロジに連続します。 @fig:adj-gallery は 3 つの関手を描画します。上の関手が下の関手に隣接したままになっている場合、2 つの関手の間にシンボル $\bot$ が入ります。

::: figure fig:adj-gallery {fig=f6-adj-gallery width=0.6}
セットとスペースの間の 3 つの関手 $D \dashv U \dashv I$。離散関手 $D$ と非離散関手 $I$ は $\mathsf{Set}$ から $\mathsf{Top}$ に進み、忘却関手 $U$ は戻ります。 $D$ は $U$ に左隣接し、$U$ は $I$ に左隣接します。プログラムは、最大 $3$ ポイントを持つセット上のすべてのトポロジをリストします。そのうちの $1$、$1$、$4$、および $29$ があります。各空間 $X$ および最大 $3$ 要素を含む各セット $S$ について、連続マップ $D(S) \to X$ および $X \to I(S)$ をカウントし、それらがすべてセット $S \to U(X)$ および $U(X) \to S$ のマップであることを確認します。
:::

離散関手 $D$ には、@sec:adj-preserves によるすべての $\mathsf{Top}$ 上の左随伴がありません。ローカルでパスに接続されたスペースには 1 つあります。このような空間 $X$ から離散空間への連続写像は、[[パス成分|パス成分]]ごとに一定なので、パス成分の集合 $\pi_0(X)$ からの写像になります。逆に、そのような空間のパス コンポーネントは開いているため、それら上で一定である各マップは連続的です (@exr:adj-pi0)。

## 対角線、積、余積

$\mathcal{C}$ を圏、$\Delta \colon \mathcal{C} \to \mathcal{C} \times \mathcal{C}$ を対角関手とし、$\Delta(Z) = (Z, Z)$ と $\Delta(f) = (f, f)$ とします。 $\mathcal{C} \times \mathcal{C}$ の射 $\Delta(Z) \to (X, Y)$ は、射のペア $Z \to X$ と $Z \to Y$ です。 @def:lim-product により、そのようなペアは $(f, g) \mapsto \langle f, g \rangle$ により射 $Z \to X \times Y$ に対応します。それで
$$ (\mathcal{C} \times \mathcal{C})(\Delta(Z), (X, Y)) \cong \mathcal{C}(Z, X \times Y) . $$
$\mathcal{C}$ に 2 項積がある場合、各ペアの積の選択は、双対形式の @thm:adj-universal-arrows による関手 $\times \colon \mathcal{C} \times \mathcal{C} \to \mathcal{C}$、および $\Delta \dashv \times$ です。同様に、$\mathcal{C}$ にバイナリ余積がある場合、$\sqcup \dashv \Delta$ は次のようになります。
$$ \mathcal{C}(X \sqcup Y, Z) \cong (\mathcal{C} \times \mathcal{C})((X, Y), \Delta(Z)) , \qquad [f, g] \mapsto (f, g) . $$
$(X, Y)$ における $\Delta \dashv \times$ の単位は投影のペア $(p_X, p_Y) \colon \Delta(X \times Y) \to (X, Y)$ であり、$Z$ におけるその単位は対角マップ $\langle 1_Z, 1_Z \rangle \colon Z \to Z \times Z$ です。 @fig:adj-diagonal は両方の付加を描画します。

::: figure fig:adj-diagonal {fig=f6-adj-diagonal width=0.85}
共積、対角線、積: $\sqcup \dashv \Delta \dashv \times$。左: 写像 $X \to Z$ と $Y \to Z$ のペア、$\mathsf{Set} \times \mathsf{Set}$ の射 $(X, Y) \to \Delta(Z)$ は 1 つの写像 $X \sqcup Y \to Z$ です。右: 写像 $Z \to X$ と $Z \to Y$ のペア、射 $\Delta(Z) \to (X, Y)$ は 1 つの写像 $Z \to X \times Y$ です。プログラムは、最大 $3$ 要素を持つすべてのセット $X$、$Y$、$Z$ を受け取ります。制限により、マップ $X \sqcup Y \to Z$ と $X \sqcup Y = (X \times \{1\}) \cup (Y \times \{2\})$ がマップのペア $X \to Z$ および $Y \to Z$ に 1 対 1 に対応していることを確認します。また、2 つの投影法により、マップ $Z \to X \times Y$ が $Z \to X$ および $Z \to Y$ のペアに対応していることもチェックします。
:::

$\mathsf{Set}$ では、左の随伴は素和集合であり、右の随伴はデカルト積です。 $\mathsf{Ab}$ では、両方とも $X \oplus Y$ の直接和であり、単位とカウントが異なります。ポセットのカテゴリでは、ポセットがすべてのバイナリの会合と結合を持っている場合、対角線の両方の随伴物が正確に存在します。

## 指数関数

$\mathsf{Set}$ では、2 つの変数のマップは、値がマップである 1 つの変数のマップです。セット $X$、$Y$、および $Z$ の場合、$Z^Y$ をすべてのマップ $Y \to Z$ のセットとします。マップ $f \colon X \times Y \to Z$ は、$\hat f(x)(y) = f(x, y)$ を使用して、カレー形式 $\hat f \colon X \to Z^Y$ を与えます。

::: proposition prop:adj-exponential (補助的な指数法則)
1. 各セット $Y$ について、関手 $- \times Y \colon \mathsf{Set} \to \mathsf{Set}$ は $(-)^Y$ に隣接したままになり、全単射 $f \mapsto \hat f$ は $\mathsf{Set}(X \times Y, Z)$ から $\mathsf{Set}(X, Z^Y)$ になります。
2. $Y$ を局所的にコンパクトなハウスドルフ空間とし、$C(Y, Z)$ をコンパクトオープン トポロジの連続マップ $Y \to Z$ の空間とする。次に、同じ全単射 $f \mapsto \hat f$ によって、$- \times Y \colon \mathsf{Top} \to \mathsf{Top}$ が $C(Y, -)$ に隣接したままになります。
:::

::: proof
1. $f \mapsto \hat f$ の逆は、$g \colon X \to Z^Y$ を $(x, y) \mapsto g(x)(y)$ に送信します。 $u \colon X' \to X$ と $k \colon Z \to Z'$ の場合、@eq:adj-natural の両側が $(x', y)$ を $k(f(u(x'), y))$ に送信するため、全単射は自然です。
2. G1 のパート 1、@thm:fsp-exponential-law により、$f$ が連続である場合、各 $\hat f(x)$ は連続であり、$\hat f \colon X \to C(Y, Z)$ は連続です。その定理のパート 2 により、局所的にコンパクトなハウスドルフ $Y$ の場合、連続 $g \colon X \to C(Y, Z)$ は、連続マップ $f(x, y) = g(x)(y)$ では $\hat f$ になります。したがって、$f \mapsto \hat f$ は連続マップ間の全単射です。 $C(Y, k)$ は $k$ との合成であり、$u \times 1_Y$ は連続であるため、自然なのはパート 1 の計算です。
:::

::: lean prop:adj-exponential
:::

$Z$ のカウントは、評価マップ $\mathrm{ev} \colon Z^Y \times Y \to Z$、$(g, y) \mapsto g(y)$、$1_{Z^Y}$ の転置です。 $X$ のユニットは $X \to (X \times Y)^Y$、$x \mapsto (y \mapsto (x, y))$ です。 @eq:adj-transpose により、各 $f \colon X \times Y \to Z$ は $\mathrm{ev} \circ (\hat f \times 1_Y)$ となり、@fig:adj-exponential は 3 つの小さなセットについてこれを示します。この命題は、有限集合のカウント $|Z|^{|X| |Y|} = (|Z|^{|Y|})^{|X|}$ を与えます。

::: figure fig:adj-exponential {fig=f6-adj-exponential width=0.85}
有限集合上のマップ $X \times Y \to Z$ とそのカリー形式。左: マップ $f \colon X \times Y \to Z$ は $\mathrm{ev} \circ (\hat f \times 1_Y)$ として考慮されます。ここで、$\mathrm{ev} \colon Z^Y \times Y \to Z$ は評価し、$\hat f \colon X \to Z^Y$ はカリー化された形式です。矢印 $\hat f \times 1_Y$ は破線です。右: $X = \{0, 1, 2\}$、$Y = \{0, 1\}$、$Z = \{0, 1\}$。$x + y$ が奇数の場合は $f(x, y) = 1$。グリッドには $f$ の値 ($1$ の塗りつぶされた点) が表示され、各列はマップ $\hat f(x) \colon Y \to Z$ です。プログラムは、カリー化が $2^6 = 64$ マップ $X \times Y \to Z$ から $(2^2)^3 = 64$ マップ $X \to Z^Y$ への全単射であること、および各 $f$ の $\mathrm{ev} \circ (\hat f \times 1_Y) = f$ であることをチェックします。また、$X$ の自然性もチェックします。$u \colon X' \to X$ の場合、$f \circ (u \times 1_Y)$ のカリー形式は $\hat f \circ u$ です。
:::

@prop:adj-exponential の 2 番目の部分は、付加言語における G1 の指数法則です。 $\mathbb{Q}$ などの一部の空間 $Y$ では、関手 $- \times Y$ には $\mathsf{Top}$ 上の右随伴がありません。 $\mathbb{Q}$ の積は一部の商マップを保持せず、@sec:adj-preserves は左随伴が商などの極限を保持することを示しています。

同じパターンがベクトル空間にも当てはまります。 $V$ をフィールド $K$ 上のベクトル空間とし、$\operatorname{Hom}(V, W)$ を線形マップ $V \to W$ の空間とする。線形写像 $U \otimes V \to W$ は、[[テンソル積|テンソル積]] (A2、@thm:tp-universal) の定義により、双線形写像 $U \times V \to W$ です。双線形マップ $\beta$ は、$U$ から $\operatorname{Hom}(V, W)$ までの線形マップ $u \mapsto \beta(u, -)$ です。それで
$$ \mathsf{Vect}_K(U \otimes V, W) \cong \mathsf{Vect}_K(U, \operatorname{Hom}(V, W)) , $$
当然、$U$、$W$、$- \otimes V \dashv \operatorname{Hom}(V, -)$ にも当てはまります。

## 画像と逆画像

ポセットは、$x \le y$ のときに射 $x \to y$ を 1 つ持つ圏であり、モノトーン マップは関手です。ポセット間では、射のすべての正方形が交換されるため、付加の自然性はそれ自体で成立します。モノトーンマップの付属 $F \dashv G$ は次のように述べています。
$$ F(x) \le y \iff x \le G(y) . $$

$f \colon X \to Y$ をセットのマップとし、$X$ と $Y$ のサブセットを包含によって順序付けします。 [[set-image|image]] $f_\ast(A) = f(A)$ と [[preimage|inverse image]] $f^\ast(B) = f^{-1}(B)$ はモノトーンであり、
$$ f(A) \subseteq B \iff A \subseteq f^{-1}(B) , $$
どちらも、それぞれの $a \in A$ に対して $f(a) \in B$ と言っているためです。つまり、$f_\ast \dashv f^\ast$。逆イメージにも右随伴があります。 $\forall_f(A) = \{y \in Y : f^{-1}(\{y\}) \subseteq A\}$にしましょう。次に、$f^{-1}(B) \subseteq A$ は、各 $y \in B$ が $A$ にファイバーを持っているとき、つまり $B \subseteq \forall_f(A)$ のときに正確に当てはまります。つまり$f_\ast \dashv f^\ast \dashv \forall_f$。

射影 $f \colon X \times Y \to Y$ の場合、$X \times Y$ のサブセット $A$ がリレーションです。次に、$f_\ast(A)$ は、一部の $x$ に対する $(x, y) \in A$ を含む $y$ のセットであり、$\forall_f(A)$ は、すべての $x$ に対する $(x, y) \in A$ を含む $y$ のセットです。論理の 2 つの量化子は、ローヴェア (@exr:adj-lawvere) の観察である逆イメージの 2 つの随伴体です。 @sec:adj-galois は、一般的にポーズセット間の付加を研究します。

::: check chk:adj-gallery
1. クォータニオン グループ $Q_8$ のアーベル化を計算し、$Q_8$ から $\mathbb{Z}/4$ までの準同型をカウントします。
2. $f \colon \{1, 2, 3\} \to \{a, b\}$ が $1, 2$ を $a$ に送信し、$3$ を $b$ に送信します。 $f_\ast(\{1\})$、$f^\ast(\{a\})$、$\forall_f(\{1, 3\})$、$\forall_f(\{1, 2\})$を計算します。
3. $Y = \{0, 1\}$ にしましょう。 $X = \{\ast\}$でユニット$X \to (X \times Y)^Y$を記述し、$|X| = 2$と$|Z| = 3$のマップ$X \times Y \to Z$を数えます。
:::
