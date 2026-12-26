---
title: 形式射
---

「アソシエーターとユニットマップのすべての図は相互に変換されます。」このままでは本当でしょうか？ $\mathcal{C}$ を、$(A \otimes A) \otimes A$ と $A \otimes (A \otimes A)$ がたまたま同じオブジェクトであるカテゴリとする。次に、$\alpha_{A, A, A}$ と ID は、このオブジェクトからそれ自体への 2 つのマップであり、それらが等しいことを強制法するものはありません。 @sec:mlch-limits では、それらが異なるカテゴリが表示されます。したがって、正確なステートメントは、オブジェクトについてではなく、常に異なる式 $(a \otimes a) \otimes a$ と $a \otimes (a \otimes a)$ について語る必要があります。

## 言葉

::: definition def:mlch-word (単語、普通の単語、標準形)
$S$をセットとします。 $S$ 上の *単語* は、これらのルールによって得られる表現です。それぞれの $s \in S$ は単語であり、記号 $I$ も単語です。 $v$ と $w$ が単語の場合、$(v \otimes w)$ は単語です。単語 $v$ の *普通の単語* $\bar v$ は、左から右に読まれた $S$ からの文字の有限シーケンスです。それで
$$ \bar s = s , \qquad \bar I = () , \qquad \overline{v \otimes w} = \bar v \, \bar w , $$
ここで、$()$ は空のシーケンスで、$\bar v \, \bar w$ は $\bar v$ の後に $\bar w$ が続くシーケンスです。文字の有限シーケンス $p$ の場合、*標準形式* $r(p)$ は次の単語です。
$$ r(()) = I , \qquad r(s) = s , \qquad r(s \, p) = s \otimes r(p) \quad \text{for } p \neq () . $$
:::

外側の括弧は省略します。シーケンス $a, b, c, d$ の標準形式は $a \otimes (b \otimes (c \otimes d))$ です。単語内に文字が複数回出現する場合があります。 @fig:mlch-words は単語をツリーとして表示します。単純な単語では、木と記号 $I$ は忘れられ、文字の順序は保たれます。

::: figure fig:mlch-words {fig=f14-mlch-words width=0.95}
単語とその平易な単語。左: $\otimes$ ごとに 1 つのノードを持つツリーとしての単語 $((I \otimes a) \otimes (b \otimes I)) \otimes c$。枝の端にある文字を左から右に読み、2 つのユニットを省略します。右: 同じ平文の単語 $a \otimes (b \otimes c)$ の標準形。
:::

## 自由モノイダル カテゴリ

射に関しては、マップ $\alpha$、$\lambda$、および $\rho$ が形成できるすべての式を採用し、公理によって強制法される場合にのみ、そのうちの 2 つを特定します。

::: definition def:mlch-free (自由モノイダル カテゴリ)
$S$をセットとします。 $S$ の *形式的な表現* は次のように構築され、それぞれ $S$ の単語の間にソースとターゲットが含まれます。すべての単語 $u$、$v$、$w$ には次の式があります。
$$ 1_v \colon v \to v , \quad \alpha_{u, v, w} \colon (u \otimes v) \otimes w \to u \otimes (v \otimes w) , \quad \lambda_v \colon I \otimes v \to v , \quad \rho_v \colon v \otimes I \to v , $$
反対方向の $\alpha_{u, v, w}^{-1}$、$\lambda_v^{-1}$、および $\rho_v^{-1}$。 $f \colon u \to v$ と $g \colon v \to w$ が式の場合、$g \circ f \colon u \to w$ は 1 になります。 $f \colon v \to w$ と $f' \colon v' \to w'$ が式の場合、$f \otimes f' \colon v \otimes v' \to w \otimes w'$ は 1 です。

$\sim$ を、同じソースとターゲットを持つ式の最小の等価関係とします。

1. $\circ$ および $\otimes$ と互換性があります。これらが定義されている場合は、$f \sim g$ および $f' \sim g'$ から $f' \circ f \sim g' \circ g$ および $f \otimes f' \sim g \otimes g'$ が続きます。
2. これには、圏の法則、$\otimes$ を関手とする 2 つの規則、および $\alpha^{-1}$、$\lambda^{-1}$、および $\rho^{-1}$ の逆関数を作成する方程式が含まれています。
3. これには、$\alpha$、$\lambda$、$\rho$、五角形 @eq:mcc-pentagon、三角形 @eq:mcc-triangle の自然性が含まれています。

**自由モノイド カテゴリ** $\mathcal{F}(S)$ は、オブジェクトとして $S$ 上の単語を持ち、射として式のクラスを持ちます。その射を *形式射 * と呼びます。
:::

ルール 1 により、演算 $\circ$ および $\otimes$ がクラスに対して定義され、ルール 2 および 3 により、モノイド カテゴリのすべての公理が成立します。したがって、$\mathcal{F}(S)$ はモノイダル圏です。各式には可逆部分しかないため、各形式射は同型射となります。

この定義は、ジェネレーターとリレーションによるグループの定義に似ています。 $\mathcal{F}(S)$ からすべてのマップを記述することはできますが、どの式が等しいかはわかりません。 $\varphi$ と $\varphi_0$ が単位 (@def:mcc-monoidal-functor) である場合、[[monoidal-functor|monoidal functor]] は厳密であることを思い出してください。

::: proposition prop:mlch-free (自由モノイダル圏の普遍的性質)
$\mathcal{C}$ をモノイド カテゴリとし、各 $s \in S$ に対して $\mathcal{C}$ のオブジェクト $X_s$ を選択します。この場合、すべての $s \in S$ に対して、$\operatorname{ev}_X(s) = X_s$ を持つ厳密なモノイド関手 $\operatorname{ev}_X \colon \mathcal{F}(S) \to \mathcal{C}$ が 1 つだけ存在します。
:::

::: proof
厳密なモノイド関手 $E$ は、$E(I) = I$ および $E(v \otimes w) = E(v) \otimes E(w)$ を満たします。単語の長さの帰納法により、値 $X_s$ によってオブジェクトの $E$ が決まります。 $\varphi$ および $\varphi_0$ の恒等式をもつ @def:mcc-monoidal-functor の方程式は $E(\alpha_{u, v, w}) = \alpha_{E(u), E(v), E(w)}$ を示し、$\lambda$ および $\rho$ についても同様です。したがって、$E$ はジェネレーターで決定され、その後、$E(g \circ f) = E(g) \circ E(f)$ と $E(f \otimes g) = E(f) \otimes E(g)$ 以降のすべての式で決定されます。これは独自性を証明します。

存在するためには、これらの方程式を単語と式に関する $E$ の定義として受け入れます。 $E$ に同じ値がある場合、2 つの式は同等であると呼びます。この関係は $\circ$ および $\otimes$ と互換性があり、$\mathcal{C}$ で成立するため、公理が含まれています。したがって、この種の最小のリレーション $\sim$ が含まれており、$E$ がクラスで定義されています。合成、恒等、およびすべての構造マップを保持するため、厳密なモノイド関手となります。
:::

オブジェクト $\operatorname{ev}_X(v)$ については $v(X)$ と書き、射 $\operatorname{ev}_X(f)$ については $f(X)$ と書きます。 $v = (a \otimes b) \otimes I$ という単語の場合、これは $v(X) = (X_a \otimes X_b) \otimes I$ です。

これで、定理がどの図についてのものかを言うことができます。 $\mathcal{C}$ の **正式な図** は、関手 $\operatorname{ev}_X$ の下の $\mathcal{F}(S)$ 内の図のイメージです。言葉で: 図の各オブジェクトには括弧で囲まれた単語が付いています。各矢印は、$\alpha$、$\lambda$、$\rho$、それらの逆数、および $\circ$ および $\otimes$ との同一性から構築されます。単語で終わる矢印の後には、同じ単語で始まる矢印のみが続きます。

::: example ex:mlch-two-formal-routes (2つの正式なルート)
$v = ((I \otimes a) \otimes (b \otimes I)) \otimes c$、@fig:mlch-wordsの言葉をしましょう。平文は $a, b, c$、通常形式は $a \otimes (b \otimes c)$ です。 1 つのルートでは、最初にユニットが削除されます。
$$ ((I \otimes a) \otimes (b \otimes I)) \otimes c \xrightarrow{(\lambda_a \otimes \rho_b) \otimes 1} (a \otimes b) \otimes c \xrightarrow{\alpha_{a, b, c}} a \otimes (b \otimes c) . $$
もう 1 つのルートは、最初にブラケットを移動し、トリプルの中央で 2 番目のユニットと出会います。
$$ \begin{aligned} v &\xrightarrow{\alpha} (I \otimes a) \otimes ((b \otimes I) \otimes c) \xrightarrow{\lambda_a \otimes 1} a \otimes ((b \otimes I) \otimes c) \\ &\xrightarrow{1 \otimes \alpha_{b, I, c}} a \otimes (b \otimes (I \otimes c)) \xrightarrow{1 \otimes (1 \otimes \lambda_c)} a \otimes (b \otimes c) . \end{aligned} $$
これらは同じ形式射です。三角形で言えば、$(1_b \otimes \lambda_c) \circ \alpha_{b, I, c} = \rho_b \otimes 1_c$。したがって、2 番目のルートは $(\lambda_a \otimes (\rho_b \otimes 1_c)) \circ \alpha_{I \otimes a, b \otimes I, c}$ です。 $\alpha$ の性質上、これは $\alpha_{a, b, c} \circ ((\lambda_a \otimes \rho_b) \otimes 1_c)$、最初のルートです。
:::

## 厳密なモノイド範疇

::: definition def:mlch-strict (厳密なモノイダル圏)
**厳密なモノイダル圏**は、各 $\alpha_{A, B, C}$、各 $\lambda_A$、および各 $\rho_A$ が恒等射であるモノイダル圏です。
:::

次に、オブジェクトとしての $(A \otimes B) \otimes C = A \otimes (B \otimes C)$ と $I \otimes A = A = A \otimes I$、そして当然のことながら、同じ方程式が射にも当てはまります。逆に、$\otimes \colon \mathcal{D} \times \mathcal{D} \to \mathcal{D}$ を関手、$I$ をオブジェクトとし、これらの方程式がオブジェクトと射に対して成り立つようにします。したがって、構造マップとして恒等式をもつ $\mathcal{D}$ は、厳密なモノイド カテゴリになります。クロネッカー積を含む行列と、構成を持つ小さなカテゴリの関手 $\mathcal{C} \to \mathcal{C}$ が例です。

厳密なモノイド範疇では、括弧なしで $X_1 \otimes X_2 \otimes \dots \otimes X_n$ と書くことができます。オブジェクト $v(X)$ は $v$ の単純な単語にのみ依存し、各 $f(X)$ は ID です。したがって、それぞれの正式な図は、些細な理由でそこに通います。

::: check chk:mlch-formal
1. $(I \otimes I) \otimes (a \otimes (b \otimes a))$ の普通語と標準形を見つけます。
2. $S = \{a\}$ にしましょう。 $\mathcal{F}(S)$ のどの単語に、単純な単語 $a$ と最大 1 つの記号 $I$ が含まれていますか?
3. $a \otimes b$ から $b \otimes a$ への形式射はありますか?
4. モノイダル圏では $X \otimes X = X$ とします。 $X$から$X$への2つの矢印$\alpha_{X, X, X}$と$1_X$の図は正式ですか?
:::
