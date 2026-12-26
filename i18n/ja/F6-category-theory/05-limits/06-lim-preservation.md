---
title: 保存と創造
---

関手はコーンをコーンに送信します。場合によっては、制限を制限に送信することもあり、場合によっては、下の階の制限がちょうど 1 階上の制限から来ることもあります。このセクションでは、これらのプロパティに名前を付け、ホム関手、忘却関手、および関手カテゴリのプロパティを見つけます。

## 3つのプロパティ

$F \colon \mathcal{C} \to \mathcal{E}$ を関手、$D \colon J \to \mathcal{C}$ をダイアグラムとします。 $D$ 上のコーン $(T, t)$ は、$F(D(u)) \circ F(t_i) = F(D(u) \circ t_i) = F(t_j)$ 以降、脚 $F(t_i)$ を備えた $F \circ D$ 上のコーン $(F(T), F t)$ を与えます。

::: definition def:lim-preserves (制限を維持、反映、作成する)
$F \colon \mathcal{C} \to \mathcal{E}$ を関手とし、$D \colon J \to \mathcal{C}$ を $J$ が小さい図とします。

1. $F$ は、$D$ の各制限 $(L, p)$ に対して、円錐 $(F(L), F p)$ が $F \circ D$ の制限である場合、$D$ の制限を保存します。 $F$ がそのような各ダイアグラムの制限を保存するとき、**制限を保存**すると言います。
2. $F$ は、$(F(T), F t)$ が $F \circ D$ の制限であるときは常に、$D$ 上の円錐 $(T, t)$ が制限である場合、$D$ の制限を反映します。
3. $F$ は、$D$ の制限を反映するときに $D$ の制限を作成します。また、$F \circ D$ の各制限 $(M, q)$ には、$D$ 上の円錐 $(T, t)$ と、$(F(T), F t)$ から $(M, q)$ までの円錐の同型写像が存在します。 $F$ がそのような各図の限界を作成するとき、**限界を作成する**と言います。

コリミットの保存、反映、作成は 2 つの特性です。
:::

::: lean def:lim-preserves
:::

2 つの事実により、これらのプロパティは使いやすくなります。まず、錐体 $m \colon T \to L$ の同型によって極限 $(L, p)$ と同型である錐体 $(T, t)$ は、それ自体が極限です。円錐 $(S, s)$ は、ちょうど 1 つの $h$ によって $L$ を因数分解するため、他の射ではなく、$m^{-1} \circ h$ によって $T$ を因数分解します。次に、@thm:lim-unique により、関手は $D$ の 1 つの制限を制限に送信するとすぐに、$D$ の制限を保存します。

創造は 3 つの特性の中で最も強力です。

::: lemma lem:lim-creates-preserves (創造は限界を与える)
$F$ で $D$ の制限を作成し、$F \circ D$ に制限を持たせます。次に、$D$ には制限があり、$F$ はそれを維持します。
:::

::: proof
$(M, q)$ を $F \circ D$ の制限値とします。定義により、$(M, q)$ と同型の $(F(T), F t)$ を持つ $D$ の上に円錐 $(T, t)$ が存在します。上記の最初の事実により、$(F(T), F t)$ は $F \circ D$ の制限となります。 $F$ は $D$ の制限を反映しているため、$(T, t)$ は $D$ の制限となります。 $F$ はこの制限を制限に送信するため、$D$ の制限を保持します。
:::

::: lean lem:lim-creates-preserves
:::

## ホム関手

ホム関手はすべての制限を保持します。これは、$\mathsf{Set}$ で読み取られる制限の定義です。

::: theorem thm:lim-hom-preserves (ホムファンクターは限界を維持します)
$\mathcal{C}$ を局所的に小さいものとし、$X$ を $\mathcal{C}$ のオブジェクトとする。ホム関手 $\operatorname{Hom}(X, -) \colon \mathcal{C} \to \mathsf{Set}$ は制限を保持します。特に、
$$ \operatorname{Hom}(X, \lim D) \cong \lim_i \operatorname{Hom}(X, D(i)) $$
各ダイアグラム $D$ に対して、マップ $h \mapsto (p_i \circ h)_i$ による制限付き。
:::

::: proof
$(L, p)$ を $D \colon J \to \mathcal{C}$ の制限値とします。 @prop:lim-set により、ダイアグラム $i \mapsto \operatorname{Hom}(X, D(i))$ の制限は、互換性のあるファミリのセット $K$ になります。つまり、各 $u \colon i \to j$ の $h_i \colon X \to D(i)$ および $D(u) \circ h_i = h_j$ を含むファミリ $(h_i)$ です。このようなファミリーは、$D$ 上に頂点 $X$ を持つ円錐形です。 @def:lim-limit とは、ちょうど 1 つの $h \colon X \to L$ の $(p_i \circ h)_i$ です。したがって、マップ $h \mapsto (p_i \circ h)_i$ は $\operatorname{Hom}(X, L)$ から $K$ への全単射です。

全単射は円錐の同型写像です。円錐の画像 $\operatorname{Hom}(X, p)$ には脚 $h \mapsto p_i \circ h$ があり、これらは全単射後の $K$ の射影です。したがって、このセクションの最初の事実によれば、これらの脚を備えた $\operatorname{Hom}(X, L)$ は限界です。
:::

::: lean thm:lim-hom-preserves
:::

この定理は、極限への射は、部分への射の互換性のある族であると述べています。よく知られているケースが 3 つあります。

1. 製品へのマップは $\operatorname{Hom}(X, Y \times Z) \cong \operatorname{Hom}(X, Y) \times \operatorname{Hom}(X, Z)$ というマップのペアです。
2. 準同型 $\mathbb{Z} \to G$ は $1$ の画像によって決定され、あらゆる画像が可能であるため、忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ は $\operatorname{Hom}(\mathbb{Z}, -)$ と同型です。したがって、$U$ は極限を保持し、$\mathsf{Ring}$ ($\operatorname{Hom}(\mathbb{Z}[x], -)$ と同型) および $\mathsf{Top}$ ($\operatorname{Hom}(\{\ast\}, -)$ と同型) の忘却関手も同様に保持します。自然同型により円錐の同型が得られるため、極限を保存する関数と同型の関手は極限も保存します。
3. $\mathsf{Mod}_R$ では、$R$ からの準同型写像が $1$ の画像になります。したがって、カーネル、製品、またはモジュールのプルバックの要素は、$\mathsf{Set}$ では同じ構造の要素です。

反変ホム関手は、極限を極限に変換します: $\operatorname{Hom}(\operatorname{colim} D, X) \cong \lim_i \operatorname{Hom}(D(i), X)$ (@exr:lim-hom-colimits)。余積 $Y \sqcup Z$ からのマップは、$Y$ と $Z$ からのマップのペアであり、コイコライザーからのマップは、2 つのイメージが一致するマップです。

## 忘れっぽい関手

群の忘れっぽい関手は、制限を維持するだけではありません。集合の極限上の群構造が存在し、脚が準同型であると求めるとユニークです。

::: proposition prop:lim-grp-creates (群の忘れっぽい関手は限界を生み出す)
忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ は制限を作成します。
:::

::: proof
$J$が小さい図を$D \colon J \to \mathsf{Grp}$とし、$U \circ D$の極限を$(M, q)$とする。 $K$ を @prop:lim-set の互換性のあるファミリのセットとする。これは、直積 $\prod_i D(i)$ のサブグループです。$(x_i)$ と $(y_i)$ に互換性がある場合は、$D(u)(x_i y_i) = D(u)(x_i) D(u)(y_i) = x_j y_j$ になります。恒等式と逆関数についても同じことが当てはまります。 @thm:lim-unique により、$\mathsf{Set}$ には錐体 $m \colon M \to K$ の同型写像が存在します。 $M$ に群法則 $x \cdot y = m^{-1}(m(x) m(y))$ を与えます。すると、$m$ は群の同型写像であり、それぞれの $q_i$ は $m$ の後の射影 $K \to D(i)$ なので、準同型写像になります。これにより、$U$ の下のイメージが $(M, q)$ 自体である $\mathsf{Grp}$ の円錐が得られます。

反射の場合、$(T, t)$ を $\mathsf{Grp}$ の円錐とし、そのイメージが $\mathsf{Set}$ の限界であるとします。すべての $i$ について、$a, b \in T$ と $t_i(a) = t_i(b)$ の 2 つの要素は等しいです。実際、1 点セットから $a$ および $b$ へのマップは、$U \circ D$ 上の同じ円錐を因数分解し、円錐は制限を一方向でのみ因数分解します。 $(S, s)$ をグループの円錐とします。 $t_i \circ h = s_i$ を持つマップ $h \colon S \to T$ は 1 つだけあります。 $x, y \in S$の場合、
$$ t_i(h(xy)) = s_i(xy) = s_i(x) s_i(y) = t_i(h(x)) \, t_i(h(y)) = t_i(h(x) h(y)) $$
すべての $i$、つまり $h(xy) = h(x) h(y)$。したがって、$h$ は準同型写像であり、集合の唯一のマップであるため、円錐を因数分解する唯一のものです。
:::

::: lean prop:lim-grp-creates
:::

同じ証明は、$\mathsf{Ab}$、$\mathsf{Ring}$、$\mathsf{CRing}$、$\mathsf{Mod}_R$ から $\mathsf{Set}$ までの忘却関手によって制限が作成されることを示しています。 $\mathsf{Set}$ には @lem:lim-creates-preserves による制限があるため、これらのカテゴリにはすべての制限があります。忘却関手は限界を保存しません。

1. $\mathsf{Grp}$ の最初のオブジェクトは自明なグループです。その基礎となるセットには 1 つの要素があり、$\mathsf{Set}$ の初期オブジェクトは空のセットです。
2. 余積 $\mathbb{Z}/2 \ast \mathbb{Z}/2$ は、@sec:lim-products により無限になります。サイズ $2$ の 2 つのセットの素結合には、$4$ 要素があります。したがって、$U$ はバイナリ余積を保存しません。
3. アーベル群の積またはイコライザーはアーベル群であるため、$\mathsf{Ab} \to \mathsf{Grp}$ を含めると制限が維持されます。余積は保存されません。$\mathbb{Z} \oplus \mathbb{Z}$ はアーベル関数ですが、$\mathbb{Z} \ast \mathbb{Z}$ はアーベル関数ではありません。

第 6 章では、このパターンについて説明します。左随伴関数を持つ関手は制限を保持し、忘却関手は左随伴関数として自由関手を持ちます。したがって、限界を保持しない忘却関手は右随伴項を持ちません。

忘却関手 $U \colon \mathsf{Top} \to \mathsf{Set}$ は新しい方法で動作します。 @thm:lim-top により、空間図の極限と極限は、基礎となる集合として基礎となる集合の極限と極限を持ちます。したがって、$U$ は制限と限界を保持します。しかし、$U$ にはそれらが反映されません。

1. $\mathbb{R}_d$ を離散トポロジーのセット $\mathbb{R}$ とします。アイデンティティ $\mathbb{R}_d \to \mathbb{R}$ は、1 つのオブジェクト $\mathbb{R}$ とそのアイデンティティを含むダイアグラム上の円錐です。 $\mathsf{Set}$ の画像は全単射なので、そこが限界です。 $\mathsf{Top}$ では、コーン $1_{\mathbb{R}}$ が連続マップによって考慮されないため、これは制限ではありません。
2. 離散トポロジと 2 つの投影を備えたセット $\mathbb{R}^2$ は、ペア $\mathbb{R}, \mathbb{R}$ 上の円錐です。画像は$\mathsf{Set}$の商品です。製品トポロジが個別ではないため、$\mathsf{Top}$ の製品ではありません。
3. 二重に、不連続トポロジに対するアイデンティティ $\mathbb{R} \to \mathbb{R}_i$ は、1 つのオブジェクト $\mathbb{R}$ を持つダイアグラム上のココネです。これは $\mathsf{Set}$ のコリミットであり、$\mathsf{Top}$ ではコリミットではありません。

したがって、$U$ は制限も限界も作成しません。空間の円錐は、その頂点に正しいトポロジがあり、セットにはトポロジが表示されない場合にのみ制限されます。

## 関手カテゴリの制限

関手 カテゴリ $[\mathcal{C}, \mathcal{E}]$ の図は、$\mathcal{C}$ の各オブジェクトで $\mathcal{E}$ の図を与えます。そこで、一度に 1 つのオブジェクトごとに制限が計算されます。

::: theorem thm:lim-pointwise (ファンクター カテゴリの制限)
$\mathcal{C}$ と $J$ を小さいものとし、$D \colon J \to [\mathcal{C}, \mathcal{E}]$ を図とします。 $\mathcal{C}$ の各オブジェクト $X$ について、$D_X \colon J \to \mathcal{E}$ をダイアグラム $i \mapsto D(i)(X)$ とし、$(L(X), p_X)$ を $D_X$ の制限とします。次に、各ファミリー $p_i = (p_{i, X})_X$ が自然変換 $L \Rightarrow D(i)$ となるように、$L$ を関手 $\mathcal{C} \to \mathcal{E}$ にする方法が 1 つだけあります。この関手では、$(L, p)$ は $D$ の制限となります。特に、$\mathcal{E}$ が完成すると $[\mathcal{C}, \mathcal{E}]$ も完成します。
:::

::: proof
$f \colon X \to Y$ を $\mathcal{C}$ の射とする。 $J$ の $u \colon i \to j$ の場合、$D(u)$ の自然性により $D(u)_Y \circ D(i)(f) = D(j)(f) \circ D(u)_X$ が得られます。それで
$$ D(u)_Y \circ D(i)(f) \circ p_{i, X} = D(j)(f) \circ D(u)_X \circ p_{i, X} = D(j)(f) \circ p_{j, X} , $$
そして、射 $D(i)(f) \circ p_{i, X}$ は、$D_Y$ 上に頂点 $L(X)$ を持つ円錐を形成します。したがって、$L(f) \colon L(X) \to L(Y)$ は 1 つだけあります。
$$ p_{i, Y} \circ L(f) = D(i)(f) \circ p_{i, X} \quad \text{for all } i . $$
この方程式は、$f$ における $p_i$ の自然性二乗であるため、$L(f)$ には他に選択肢はありません。 $g \colon Y \to Z$ の場合、方程式を 2 回使用することで、$L(g) \circ L(f)$ と $L(g \circ f)$ の両方が $g \circ f$ の方程式を満たします。これらは $D_Z$ で同じ円錐を因数分解するため、等しくなります。同じく$L(1_X) = 1_{L(X)}$。したがって、$L$ は関手であり、各 $p_i$ は自然であり、$D(u) \circ p_i = p_j$ が各 $X$ で成り立つため、$(L, p)$ は $D$ 上の円錐になります。

$(T, t)$ を $t_i \colon T \Rightarrow D(i)$ を持つ $D$ 上の円錐とします。各 $X$ で、射 $t_{i, X}$ は $D_X$ 上に円錐を形成するため、$p_{i, X} \circ m_X = t_{i, X}$ を持つ $m_X \colon T(X) \to L(X)$ は 1 つだけ存在します。 $f \colon X \to Y$ の場合、射 $L(f) \circ m_X$ と $m_Y \circ T(f)$ は両方とも次のようになります。
$$ p_{i, Y} \circ L(f) \circ m_X = D(i)(f) \circ t_{i, X} = t_{i, Y} \circ T(f) = p_{i, Y} \circ m_Y \circ T(f) . $$
これらは $D_Y$ に対して同じ円錐を因数分解するため、等しく、$m$ は自然です。各コンポーネントは一意であるため、これは円錐の唯一の射です。
:::

::: lean thm:lim-pointwise
:::

デュアル ステートメントは各オブジェクトでコリミットを計算するため、$[\mathcal{C}, \mathsf{Set}]$ は完全かつ共完全です。以下に 3 つの例を示します。

1. *アクション。* $G$ セットは関手 $\mathsf{B}G \to \mathsf{Set}$ です。 2 つの $G$ セット $X$ と $Y$ の製品は、$X \times Y$ と $g \cdot (x, y) = (g \cdot x, g \cdot y)$ です。余積は素結合であり、$G$ が各部分に作用します。
2. *矢印。* 関手 $\mathsf{2} \to \mathsf{Set}$ はマップ $f \colon A \to B$ です。 $f$と$f' \colon A' \to B'$の積は$f \times f' \colon A \times A' \to B \times B'$になります。
3. *プレシーブ。* 空間 $X$ の場合、$X$ の開集合のポセット上のプレシーブは関手 カテゴリを形成します。プレシーブ $C(-, \mathbb{R})$ と $C(-, \mathbb{Z})$ の積により、$C(V, \mathbb{R}) \times C(V, \mathbb{Z})$ が開集合 $V$ に割り当てられます。

定理は 2 つの極限を交換するための規則を与えます。 $I$ と $J$ を小さいものとし、$D \colon I \times J \to \mathcal{E}$ を関数とします。 @thm:fnt-bifunctor により、$D$ は関手 $I \to [J, \mathcal{E}]$ であり、関手 $J \to [I, \mathcal{E}]$ でもあります。

::: corollary cor:lim-commute (制限付きで通勤を制限する)
$\mathcal{E}$ を完全なものとし、$D \colon I \times J \to \mathcal{E}$ を $I$ と $J$ が小さい関手とする。それから
$$ \lim_{i} \lim_{j} D(i, j) \cong \lim_{(i, j)} D(i, j) \cong \lim_{j} \lim_{i} D(i, j) . $$
:::

::: proof
ダイアグラム $i \mapsto \lim_j D(i, j)$ 上の頂点 $T$ を持つ円錐は、$i$ と互換性のある射 $T \to \lim_j D(i, j)$ の族です。 @def:lim-limit により、そのような各射は、$j$ で互換性のあるファミリー $T \to D(i, j)$ になります。したがって、円錐は $I$ および $J$ の射と互換性のあるファミリー $t_{ij} \colon T \to D(i, j)$ です。これらは $I \times J$ の射を生成するため、これは $D$ 上の円錐になります。 $T$ では対応が自然であるため、2 つの極限は同じプレシーフ $\operatorname{Cone}(-, D)$ を表し、@prop:lim-representation と @thm:yon-unique によって同型になります。 2 番目の同型写像には対称性が続きます。
:::

::: lean cor:lim-commute
:::

たとえば、$(X \times Y) \times Z \cong X \times (Y \times Z)$ は、どちらも 3 つのオブジェクトの離散ダイアグラムの制限であるためです。 $\mathsf{Grp}$ の $f \times f' \colon A \times A' \to B \times B'$ のカーネルは $\ker f \times \ker f'$ です。カーネルはイコライザーであり、イコライザーはプロダクトと互換性があるためです。一般に、限界はコリミットと互換性がありません。 @sec:lim-filtered は、そうするケースを見つけました。

::: check chk:lim-preservation
1. 忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ は、余積 $\mathbb{Z} \oplus \mathbb{Z}$ を 2 つの包含とともに集合の余積に送信しますか?
2. 関手 $\operatorname{Hom}(\{\ast\}, -) \colon \mathsf{Top} \to \mathsf{Set}$ が忘却関手と同型であることを示します。
3. $G = \mathbb{Z}/2$ を加算により $X = G$ に作用させ、1 点集合 $Y$ に作用させます。 $G$ セットのカテゴリで、$X$ と $Y$ の積と余積の要素数と軌道数を求めます。
:::
