---
title: 古いカテゴリから新しいカテゴリ
---

グループにはサブグループ、積、商があり、それぞれの構造によって古いグループから新しいグループが作成されます。カテゴリにも構造があります。このセクションでは、そのうちの 4 つを示します。反対のカテゴリ、2 つのカテゴリの積、オブジェクト上のスライス カテゴリ、およびサブカテゴリです。最初のものは、本の残りの部分の作業を半分にするルールも示しています。

## 反対の圏

::: definition def:cat-opposite (反対のカテゴリー)
$\mathcal{C}$ をカテゴリとします。 **反対のカテゴリ** $\mathcal{C}^{\mathrm{op}}$ には、$\mathcal{C}$ およびホムセット $\mathcal{C}^{\mathrm{op}}(X, Y) = \mathcal{C}(Y, X)$ と同じオブジェクトがあります。 $f \colon X \to Y$ で与えられる $\mathcal{C}^{\mathrm{op}}$ の射を $f^{\mathrm{op}} \colon Y \to X$ と書きます。コンポジットは $f^{\mathrm{op}} \circ g^{\mathrm{op}} = (g \circ f)^{\mathrm{op}}$ で、$X$ の正体は $1_X^{\mathrm{op}}$ です。
:::

::: lean def:cat-opposite
:::

$\mathcal{C}^{\mathrm{op}}$ の公理は、$\mathcal{C}$ の公理を逆から読んだものです。たとえば、$\mathcal{C}^{\mathrm{op}}$ の結合性は次のようになります。
$$ f^{\mathrm{op}} \circ (g^{\mathrm{op}} \circ h^{\mathrm{op}}) = (h \circ g \circ f)^{\mathrm{op}} = (f^{\mathrm{op}} \circ g^{\mathrm{op}}) \circ h^{\mathrm{op}} . $$
逆を 2 回行うと、$\mathcal{C}$ が返されます: $(\mathcal{C}^{\mathrm{op}})^{\mathrm{op}} = \mathcal{C}$。

::: example ex:cat-opposite (反対のカテゴリー)
1. 予約注文のカテゴリ $\le$ の反対は、逆注文のカテゴリ $\ge$ です。 @fig:cat-opposite は $\mathsf{3}$ と $\mathsf{3}^{\mathrm{op}}$ を描画します。
2. $\mathsf{B}M$ の反対は、積 $a * b = ba$ を持つ反対モノイド $M^{\mathrm{op}}$ の $\mathsf{B}$ です。グループ $G$ の場合、マップ $g \mapsto g^{-1}$ は、$(gh)^{-1} = h^{-1} g^{-1}$ 以降、$G^{\mathrm{op}}$ と $G$ と一致します。
3. $\mathrm{Mat}_K$ の逆は、行列 $A \colon m \to n$ を $A^{\mathrm{op}} \colon n \to m$ に送信します。転置 $A \mapsto A^{T}$ も $n$ から $m$、$(BA)^T = A^T B^T$ になります。したがって、$\mathrm{Mat}_K^{\mathrm{op}}$ は $\mathrm{Mat}_K$ と同じ形状になります。
4. $\mathsf{Set}^{\mathrm{op}}$ の射 $X \to Y$ は関数 $Y \to X$ です。この圏は$\mathsf{Set}$と同じ形状ではありません。第 3 章では、$X$ をそのべき集合に送信することにより、$\mathsf{FinSet}^{\mathrm{op}}$ が有限ブール代数の圏の形状を持つことを示します。
:::

::: figure fig:cat-opposite {fig=f6-cat-opposite width=0.85}
カテゴリ $\mathsf{3}$ とその反対。左: $a \colon 0 \to 1$、$b \colon 1 \to 2$、$b \circ a$。右: 同じオブジェクトをすべての矢印を反転させたもの。 $b^{\mathrm{op}}$ と $a^{\mathrm{op}}$ の合成は $a^{\mathrm{op}} \circ b^{\mathrm{op}} = (b \circ a)^{\mathrm{op}}$ です。プログラムは、$\mathsf{3}$ のすべての矢印を反転すると、次数 $2 < 1 < 0$ のカテゴリが得られることを確認します。
:::

## 二元性

カテゴリに関するステートメントは、オブジェクト、射、ソース、ターゲット、複合物、および恒等から構築されるステートメントです。その *二重ステートメント* は、すべての矢印を反転したときに得られるステートメントです。つまり、ソースとターゲットを交換し、各複合 $g \circ f$ を $f \circ g$ に置き換えます。たとえば:

|声明 |二重ステートメント |
| --- | --- |
| $f$ は単相性です | $f$ は準同型です |
| $f$ は分割単相性です。 $f$ は分割エピモフィズムです。
| $f$ は同型写像です。 $f$ は同型写像です。
| $r$ は $m$ の撤回です | $s$ は $e$ | のセクションです。
|三角形 $h = g \circ f$ は通勤します |三角形 $h = f \circ g$ は通勤します |

ステートメント $S$ は、その双対が $\mathcal{C}$ の $f$ で真であるとき、まさに $\mathcal{C}^{\mathrm{op}}$ の射 $f^{\mathrm{op}}$ で真です。たとえば、$f^{\mathrm{op}} \circ g^{\mathrm{op}} = f^{\mathrm{op}} \circ h^{\mathrm{op}}$ は $g \circ f = h \circ f$ と言っているため、$f^{\mathrm{op}}$ は、$f$ が $\mathcal{C}$ の準同型であるとき、まさに $\mathcal{C}^{\mathrm{op}}$ の単型です。

::: theorem thm:cat-duality (The duality principle) {lean="none: the principle speaks about all statements in the language of categories, and Lean has no object for such statements, only the opposite category itself"}
カテゴリに関するステートメントがすべてのカテゴリに当てはまる場合、その二重ステートメントはすべてのカテゴリに当てはまります。
:::

::: proof
すべてのカテゴリで $S$ が成立し、カテゴリを $\mathcal{C}$ とします。すると、$S$ は $\mathcal{C}^{\mathrm{op}}$ に成り立ちます。 $\mathcal{C}^{\mathrm{op}}$ のステートメントは、$\mathcal{C}$ の二重ステートメントです。したがって、$S$ の双対は $\mathcal{C}$ で成り立ちます。
:::

このルールは**二元性の原理**です。したがって、カテゴリの公理のみを使用する各証明は 2 つの定理を証明します。 @thm:cat-split-iso は最後の行でそれを使用しました。分割単型性が単型性であるという @sec:cat-mono-epi の事実、および $m' \circ m$ が 1 のとき $m$ が単型性であるという事実は、新たな証明のない準同型について双対性を持っています。第 5 章では、極限の双対はコリミットであり、第 6 章では、左随伴物の双対は右随伴物です。

この原則は、すべてのカテゴリで真となるステートメントにのみ適用されます。 「$\mathsf{Set}$ のすべての単型が分割」というステートメントは 1 つの圏に関するものであり、その二重の「$\mathsf{Set}$ のすべての単型が分割」は、写像 $\varnothing \to \{0\}$ によって偽となります。

## 2 つの圏の積

::: definition def:cat-product-category (製品カテゴリー)
$\mathcal{C}$ と $\mathcal{D}$ をカテゴリとします。 **製品カテゴリ** $\mathcal{C} \times \mathcal{D}$ には、オブジェクトとして $\mathcal{C}$ の $X$ と $\mathcal{D}$ の $Y$ を持つ $(X, Y)$ のペアがあり、射 $(X, Y) \to (X', Y')$ として、$\mathcal{C}$ の $f \colon X \to X'$ と $(f, g)$ と $\mathcal{D}$ のペア $(f, g)$ があります。構成とアイデンティティは、$(f', g') \circ (f, g) = (f' \circ f, g' \circ g)$ および $1_{(X, Y)} = (1_X, 1_Y)$ の各座標で取得されます。
:::

::: lean def:cat-product-category
:::

::: example ex:cat-product-category (製品カテゴリー)
1. 予約注文 $P$ および $Q$ の場合、製品 $P \times Q$ は、$p \le p'$ および $q \le q'$ の場合、$(p, q) \le (p', q')$ との予約注文のカテゴリになります。
2. $\mathsf{2} \times \mathsf{2}$ には、$(0, 0)$、$(0, 1)$、$(1, 0)$、$(1, 1)$、および $9$ 射の 4 つのオブジェクトがあります。これは可換平方です。$(0, 0)$ から $(1, 1)$ への 2 つのパスは 1 つの射を与えます。したがって、カテゴリ $\mathcal{C}$ の可換正方形は、$\mathcal{C}$ 内の $\mathsf{2} \times \mathsf{2}$ の画像になります。
3. グループ $G$ および $H$ の場合、$\mathsf{B}G \times \mathsf{B}H$ は $\mathsf{B}(G \times H)$ です。
4. $\mathsf{Grp} \times \mathsf{Set}$ の射は、準同型射と関数のペアです。第 2 章では、このような積を 2 つの変数のマップ ($(G, S) \mapsto$ やマップのセット $S \to G$ など) に使用します。
:::

## スライスのカテゴリ

$X$ によってインデックス付けされたセットのファミリーは、マップ $p \colon A \to X$ を持つセット $A$ です。インデックス $x$ を持つメンバーはファイバー $p^{-1}(x)$ です。家族のマップはインデックスを尊重する必要があります。スライス カテゴリはこれを矢印に入れます。

::: definition def:cat-slice (スライスのカテゴリ)
$X$ をカテゴリ $\mathcal{C}$ のオブジェクトとする。 **スライス カテゴリ** $\mathcal{C}/X$ は、オブジェクトとして $\mathcal{C}$ の射 $p \colon A \to X$ を持ちます。 $p \colon A \to X$ から $q \colon B \to X$ への射は、$\mathcal{C}$ と $q \circ f = p$ の射 $f \colon A \to B$ です。構成と正体は$\mathcal{C}$のものです。
:::

::: lean def:cat-slice
:::

条件 $q \circ f = p$ は、三角形が可換であることを示します (@fig:cat-slice、パネル (a))。 $f$ と $f'$ が、$p$ から $q$ へ、および $q$ から $r$ への $\mathcal{C}/X$ の射である場合、合成は再び $\mathcal{C}/X$ の射となります。

::: example ex:cat-slice (スライスのカテゴリ)
1. $\mathsf{Set}/X$ は、$X$ によってインデックス付けされたセットのファミリーのカテゴリです。 $p$ から $q$ への射 $f$ は、各 $x$ に対して、ファイバー $p^{-1}(x)$ をファイバー $q^{-1}(x)$ に送信します。
2. $\mathsf{Top}/X$ は、$X$ 上のスペースのカテゴリです。 @fig:cat-slice は、$t \mapsto e^{2\pi i t}$ によって円 $S^1$ 上に $\mathbb{R}$ が表示され、$z \mapsto z^2$ によってそれ自身の上に $S^1$ が表示されます。マップ $t \mapsto e^{\pi i t}$ は、$(e^{\pi i t})^2 = e^{2 \pi i t}$ 以降、それらの間の射です。カバースペースはこのカテゴリに属します。
3. ポセット $P$ と要素 $x$ の場合、スライス $P/x$ は要素 $y \le x$ のカテゴリであり、順序は $P$ です。矢印 $y \to x$ は最大 1 つであるため、$P/x$ のオブジェクトは $x$ の下の要素になります。
4. フィールド $K$ の場合、スライス $\mathsf{CRing}/K$ は $K$ と準同型のリングをオブジェクトとして持ちます。準同型 $\mathbb{Z}[t] \to K$ は、(A4, @prop:pring-universal) による $K$ の要素の選択です。
:::

::: figure fig:cat-slice {fig=f6-cat-slice width=1}
スライスの圏です。 (a) $p \colon A \to X$ から $q \colon B \to X$ への射 $f$ は、$q \circ f = p$ を持つ矢印です。 (b) $t \mapsto e^{2 \pi i t}$ により、円上の空間としての線。円上の螺旋として描画されます。 (c) $z \mapsto z^2$ によるそれ自体の上の円。写像 $f(t) = e^{\pi i t}$ は (b) から (c) への射です。プログラムはさまざまなポイントで $(e^{\pi i t})^2 = e^{2 \pi i t}$ をチェックします。
:::

スライス カテゴリにはオブジェクト $1_X \colon X \to X$ があり、各オブジェクト $p \colon A \to X$ にはそれに対する射が 1 つだけ、つまり $p$ 自体があります。第 5 章では、このようなオブジェクト端末を呼び出します。

## サブ圏

::: definition def:cat-subcategory (サブカテゴリと完全なサブカテゴリ)
カテゴリ $\mathcal{C}$ の **サブカテゴリ** $\mathcal{D}$ は、$\mathcal{C}$ のオブジェクトのクラスであり、それぞれ 2 つのサブセット $\mathcal{D}(X, Y) \subseteq \mathcal{C}(X, Y)$ です。これらは 1 つの条件を満たさなければなりません。$\mathcal{D}$ には、そのオブジェクトのアイデンティティとその構成可能な射の合成が含まれています。 $\mathcal{D}$ のすべてのオブジェクト $X$ および $Y$ の $\mathcal{D}(X, Y) = \mathcal{C}(X, Y)$ の場合、これは **完全なサブカテゴリ** です。
:::

::: lean def:cat-subcategory
:::

サブカテゴリは、$\mathcal{C}$ の構成を持つカテゴリです。完全なサブカテゴリは、そのオブジェクトによってのみ修正されます。

::: example ex:cat-subcategories (サブカテゴリー)
1. アーベル群の準同型は群の準同型であるため、$\mathsf{Ab}$ は $\mathsf{Grp}$ の完全なサブカテゴリです。 $\mathsf{CRing}$ は $\mathsf{Ring}$ の完全なサブカテゴリであり、$\mathsf{Grp}$ は $\mathsf{Mon}$ の完全なサブカテゴリです。
2. $\mathsf{Haus}$ は $\mathsf{Top}$ の完全なサブカテゴリであり、$\mathsf{FinSet}$ (有限集合とそれらの間のすべての関数) は $\mathsf{Set}$ の完全なサブカテゴリです。
3. セットと単射関数は、完全ではない $\mathsf{Set}$ のサブカテゴリを形成します。
4. カテゴリ、そのオブジェクトおよびその同型の中心は、カテゴリがグループイドでない限り、完全ではないサブカテゴリです。
5. $\mathsf{Grp}$ は $\mathsf{Set}$ のサブカテゴリではありません。グループは製品とのセットであり、セットではありません。第 2 章では、積を忘れた関手によってそれらを関連付けます。
:::

::: pitfall pit:cat-mono-in-subcategory (答えはカテゴリーによって異なります)
$\mathcal{D}$ ではテストするペア $g$、$h$ が少ないため、サブカテゴリ $\mathcal{D}$ の射は、$\mathcal{C}$ ではなく、$\mathcal{D}$ の準射となる可能性があります。包含 $\mathbb{Q} \to \mathbb{R}$ は、$\mathsf{Haus}$ の準同型であり、$\mathsf{Top}$ の準同型ではありません。同様に、$\mathcal{D}$ がいっぱいでない限り、$\mathcal{D}$ のオブジェクト間の $\mathcal{C}$ の同型は $\mathcal{D}$ に存在する必要はありません。射を mono、epi、または iso と呼ぶときは、必ずカテゴリに名前を付けます。
:::

::: check chk:cat-constructions
1. 「$g \circ f$ は単型であるため、$f$ は単型である」というステートメントの双対は何ですか?
2. $\mathsf{2} \times \mathsf{3}$ には射がいくつありますか?
3. $12$ の約数のカテゴリに、$6$ 上のスライスのオブジェクトをリストします。
:::
