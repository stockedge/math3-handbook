---
title: コヒーレンス定理
---

厳密なモノイダル圏では、すべての形式射は恒等式です。各モノイダル カテゴリは厳密なカテゴリと同等です。したがって、すべての正式な図は通勤しているようです。ギャップがあります。同値 $\Lambda$ は強い関手であり、厳密な関手ではありません。 $\alpha$ を、マップ $\varphi$ までのみ恒等である射に送信します。私たちはこれらの地図に従わなければなりません。

## 声明

::: theorem thm:mlch-coherence (マクレーンのコヒーレンス定理)
$S$ をセットとし、$v$ と $w$ を $S$ 上の単語とします。 $\bar v = \bar w$ の場合、自由モノイダル圏 $\mathcal{F}(S)$ には射 $v \to w$ が 1 つだけ存在し、これは同型射です。 $\bar v \neq \bar w$ の場合は、何もありません。
:::

::: corollary cor:mlch-diagrams (通勤の正式な図)
$\mathcal{C}$ をモノイダル圏とし、$X_s$ を $s \in S$ に対する $\mathcal{C}$ のオブジェクトとする。

1. $f, g \colon v \to w$ が形式射であれば、$f(X) = g(X)$ になります。したがって、$\mathcal{C}$ の各形式図は交換されます。
2. $f(X) \colon v(X) \to w(X)$ の同型は、オブジェクト $X_s$ では自然です。
:::

@thm:mlch-coherenceの証明の計画:

1. 存在: 括弧を右に移動し、単位を削除することで、各単語を通常の形式に戻します。
2. 一意性を高めるために、@thm:mlch-strictification の関手 $\Lambda$ を $\mathcal{C} = \mathcal{F}(S)$ に適用します。各単語 $v$ に対して、1 つの同型 $\varphi_v \colon N(v) \to \Lambda(v)$ を構築します。ここで、$N(v)$ は $\bar v$ のみに依存します。
3. 各ジェネレータ $f \colon v \to w$ は $\Lambda(f) \circ \varphi_v = \varphi_w$ を満たします。これはすべての形式射に当てはまります。
4. したがって、$\Lambda(f) = \varphi_w \circ \varphi_v^{-1}$ は $v$ と $w$ のみに依存します。関手 $\Lambda$ は忠実であるため、$f$ も $v$ と $w$ のみに依存します。

## 証拠

::: proof
*平文が異なる場合、射はありません。* 各 $\alpha$、$\lambda$、および $\rho$ のソースとターゲットは同じ平文を持ち、恒等式と逆元の平文も同様です。このプロパティはコンポジットに渡されます。 $\overline{v \otimes v'} = \bar v \, \bar v'$ から $f \otimes f'$ に渡されます。したがって、それぞれの形式射は、同じ単純な単語を持つ単語間を移動します。

*存在。* まず、文字のすべての有限シーケンス $p$ および $q$ について、正規形の間に形式射 $j_{p, q} \colon r(p) \otimes r(q) \to r(p \, q)$ が存在することを示します。 $p = ()$ の場合は、$\lambda$ を選択してください。 $q = ()$ の場合は、$\rho$ を選択してください。ここで両方とも空ではないものとします。 $p$の長さに対して誘導を使用します。 $p = s$ が 1 文字の場合、$s \otimes r(q) = r(s \, q)$ となり、ID が取得されます。 $p = s \, p'$ と $p' \neq ()$ の場合は、
$$ (s \otimes r(p')) \otimes r(q) \xrightarrow{\alpha} s \otimes (r(p') \otimes r(q)) \xrightarrow{1 \otimes j_{p', q}} s \otimes r(p' \, q) = r(p \, q) . $$
次に、各単語 $v$ が形式射 $n_v \colon v \to r(\bar v)$ を持つことを示します。手紙と $I$ の場合は ID を取得します。 $v = u \otimes w$ の場合は、$n_v = j_{\bar u, \bar w} \circ (n_u \otimes n_w)$ を使用します。すべての形式射は同型です。したがって、$\bar v = \bar w$ の場合、$n_w^{-1} \circ n_v \colon v \to w$ は形式射です。

*マップは $\varphi_v$ です。* $\Lambda \colon \mathcal{F}(S) \to \mathcal{D}$ を $\mathcal{C} = \mathcal{F}(S)$ の @thm:mlch-strictification の関手とするため、$\mathcal{D} = \mathcal{E}(\mathcal{F}(S))$ は厳密になります。単語 $v$ と $\bar v = s_1, \dots, s_n$ を入力してみましょう
$$ N(v) = \Lambda(s_1) \otimes \Lambda(s_2) \otimes \dots \otimes \Lambda(s_n) , $$
$n = 0$ の場合は $N(v) = I$。 $\mathcal{D}$ は厳密であり、$N(v \otimes w) = N(v) \otimes N(w)$ であるため、括弧は必要ありません。同型写像 $\varphi_v \colon N(v) \to \Lambda(v)$ を帰納的に定義します。文字の場合、$\varphi_s$ が ID です。単語 $I$ の場合、マップは $\varphi_0 \colon I \to \Lambda(I)$ になります。製品の場合は、
$$ \varphi_{v \otimes w} = \varphi_{v, w} \circ (\varphi_v \otimes \varphi_w) \colon N(v) \otimes N(w) \to \Lambda(v) \otimes \Lambda(w) \to \Lambda(v \otimes w) . $$ {#eq:mlch-phi-recursion}

*主張。* それぞれの形式射 $f \colon v \to w$ について、
$$ \Lambda(f) \circ \varphi_v = \varphi_w . $$ {#eq:mlch-claim}
双方とも$N(v) = N(w)$からスタートします。ジェネレーターの主張を確認し、次にそれらを組み合わせる方法を確認します。

*アソシエータ。* 2 つの括弧は次のことを示します。
$$ \begin{aligned} \varphi_{(u \otimes v) \otimes w} &= \varphi_{u \otimes v, w} \circ (\varphi_{u, v} \otimes 1) \circ (\varphi_u \otimes \varphi_v \otimes \varphi_w) , \\ \varphi_{u \otimes (v \otimes w)} &= \varphi_{u, v \otimes w} \circ (1 \otimes \varphi_{v, w}) \circ (\varphi_u \otimes \varphi_v \otimes \varphi_w) . \end{aligned} $$
$\mathcal{D}$ のアソシエータは ID です。したがって、$\Lambda$ に対する @def:mcc-monoidal-functor の最初の方程式は $\Lambda(\alpha_{u, v, w}) \circ \varphi_{u \otimes v, w} \circ (\varphi_{u, v} \otimes 1) = \varphi_{u, v \otimes w} \circ (1 \otimes \varphi_{v, w})$ になります。 $\varphi_u \otimes \varphi_v \otimes \varphi_w$ で構成し、$\alpha_{u, v, w}$ のクレームを取得します。 @fig:mlch-ladder は、3 文字のこの手順を示しています。

*ユニットマップ* $\varphi_{I \otimes v} = \varphi_{I, v} \circ (\varphi_0 \otimes \varphi_v) = \varphi_{I, v} \circ (\varphi_0 \otimes 1) \circ \varphi_v$があります。 @def:mcc-monoidal-functor と $\mathcal{D}$ の $\lambda = 1$ の 2 番目の方程式は、$\Lambda(\lambda_v) \circ \varphi_{I, v} \circ (\varphi_0 \otimes 1) = 1$ となります。つまり$\Lambda(\lambda_v) \circ \varphi_{I \otimes v} = \varphi_v$。 3 番目の方程式は、$\rho_v$ の要求を示します。

*組み合わせ。* この主張はアイデンティティにも当てはまります。 $f \colon u \to v$ と $g \colon v \to w$ に当てはまる場合は、$\Lambda(g \circ f) \circ \varphi_u = \Lambda(g) \circ \varphi_v = \varphi_w$ になります。 $f \colon v \to w$ に当てはまる場合は、$\Lambda(f^{-1}) \circ \varphi_w = \Lambda(f)^{-1} \circ \Lambda(f) \circ \varphi_v = \varphi_v$ になります。それが $f \colon v \to w$ と $f' \colon v' \to w'$ に当てはまる場合、$\varphi$ の自然性は次のようになります。
$$ \Lambda(f \otimes f') \circ \varphi_{v \otimes v'} = \varphi_{w, w'} \circ (\Lambda(f) \otimes \Lambda(f')) \circ (\varphi_v \otimes \varphi_{v'}) = \varphi_{w, w'} \circ (\varphi_w \otimes \varphi_{w'}) = \varphi_{w \otimes w'} . $$
それぞれの形式射はこれらの方法で構築されるため、@eq:mlch-claim はすべてに当てはまります。

*一意性。* $f, g \colon v \to w$ を形式射とする。 @eq:mlch-claim、$\Lambda(f) = \varphi_w \circ \varphi_v^{-1} = \Lambda(g)$ による。関手 $\Lambda$ は忠実なので、$f = g$ になります。
:::

::: figure fig:mlch-ladder {fig=f14-mlch-ladder width=0.95}
アソシエータのクレーム。 2 つの列は、$\varphi_v$ と $\varphi_w$ ($v = (a \otimes b) \otimes c$ と $w = a \otimes (b \otimes c)$) のレシピです。これらは同じオブジェクト $N$ から開始し、最初に 2 つの要素 (左側の $a, b$ と右側の $b, c$) を結合します。最後の行は$\Lambda(\alpha)$です。外側の正方形は 3 つの因子に対するモノイド関手の規則であり、厳密な圏の結合子の代わりに単位が与えられます。
:::

::: proof
*@cor:mlch-diagrams の証明。* @thm:mlch-coherence、$f = g$ による $\mathcal{F}(S)$、つまり $f(X) = \operatorname{ev}_X(f) = \operatorname{ev}_X(g) = g(X)$。正式なダイアグラムは $\mathcal{F}(S)$ のダイアグラムのイメージであり、同じソースとターゲットを持つ 2 つのコンポジットは同等です。

パート 2 では、$h_s \colon X_s \to Y_s$ を $\mathcal{C}$ の射とします。単語 $v$ の場合、各文字に $h_s$ を、各 $I$ に $1_I$ を配置した場合に得られる射を $v(h) \colon v(X) \to v(Y)$ とします。 $w(h) \circ f(X) = f(Y) \circ v(h)$ を表示する必要があります。 $f = \alpha$、$\lambda$、または $\rho$ の場合、これは $\mathcal{C}$ のこれらのマップの自然さです。それは逆関数、合成関数、そして交換則に従ってテンソル積に渡されます。
:::

これは、@thm:mlch-strictification と合わせて、F6 が述べているようにコヒーレンス定理 (@thm:mcc-coherence) を証明します。五角形、三角形、ケリーの定理を使用しましたが、他には何も使用しませんでした。

## 使い方

::: example ex:mlch-one-line (1行で書かれた方程式)
モノイド カテゴリでは、$((A \otimes I) \otimes B) \otimes C$ から $A \otimes (B \otimes C)$ までの 2 つのマップを比較します。最初の方法では、ユニットを一度に取り外してからブラケットを移動します。
$$ \alpha_{A, B, C} \circ ((\rho_A \otimes 1_B) \otimes 1_C) . $$
2 番目の例では、最初にブラケットを移動し、最後にユニットを削除します。
$$ (1_A \otimes \lambda_{B \otimes C}) \circ (1_A \otimes \alpha_{I, B, C}) \circ \alpha_{A, I \otimes B, C} \circ (\alpha_{A, I, B} \otimes 1_C) . $$
どちらも単語 $((a \otimes I) \otimes b) \otimes c$ から単語 $a \otimes (b \otimes c)$ への形式射であるため、@cor:mlch-diagrams によって等しくなります。手書きの証明では、@thm:mnct-kelly の最初の方程式、$\alpha$ の自然性、三角形をこの順序で使用します。
:::

※本編のお約束※ ここからは括弧なしで$A \otimes B \otimes C$と書き、$I \otimes A$、$A \otimes I$は$A$と書きます。コヒーレンス定理が許す限り、式では $\alpha$、$\lambda$、および $\rho$ を省略します。括弧のない式は、必要な箇所に括弧と形式射を入れた場合に得られる式を表します。 @cor:mlch-diagrams により、ソースとターゲットの括弧を修正した後、これを行う各方法で同じ射が得られます。たとえば、$f \colon A \otimes B \to C$ と $g \colon D \to B \otimes E$ とします。式
$$ (f \otimes 1_E) \circ (1_A \otimes g) \colon A \otimes D \to C \otimes E $$
$1_A \otimes g$ は $A \otimes (B \otimes E)$ で終わり、$f \otimes 1_E$ は $(A \otimes B) \otimes E$ で始まるため、ギャップがあります。適合する唯一の形式射は $\alpha_{A, B, E}^{-1}$ です。この章の残りの部分では地図が主題であり、まだ地図を書いています。

::: check chk:mlch-coherence
1. 証明の中で、どこで $\Lambda$ が忠実である必要があり、どこで $\mathcal{D}$ が厳密である必要がありますか?
2. $\lambda_I = \rho_I$ は @cor:mlch-diagrams のケースですか?これを @thm:mnct-kelly の 3 番目の方程式の証明として使用できますか?
3. $v = (a \otimes b) \otimes (c \otimes d)$の証明のマップ$n_v$を書きます。
:::
