---
title: 製品とイコライザーによる制限
---

小さなカテゴリと同じくらい多くの図の形状がありますが、すべての制限を構築するには 2 つの形状で十分です。プロダクトはダイアグラムのすべてのオブジェクトを収集し、イコライザーはそのすべての射を強制法します。このセクションではこれを証明し、それを使用して通常のカテゴリのどれにすべての制限があるかを決定します。

## 完全なカテゴリ

::: definition def:lim-complete (完全および共完全のカテゴリ)
カテゴリ $\mathcal{C}$ は、$J$ が小さいすべてのダイアグラム $D \colon J \to \mathcal{C}$ に制限がある場合、**完全なカテゴリ** です。このようなすべての図にコリミットがある場合、それは **共完全カテゴリ** です。すべての有限図に限界がある場合、有限図にも限界があります。
:::

::: lean def:lim-complete
:::

形状は小さくなければならず、対象となる完全なカテゴリは大きくなります。第 7 章では、制限がすべて小さい小さなカテゴリが予約注文であることを示します。

## 建設

$D \colon J \to \mathcal{C}$を図にします。 $\mathsf{Set}$ では、互換ファミリは、射 $u \colon i \to j$ ごとに 1 つの方程式 $D(u)(x_i) = x_j$ を満たす積 $\prod_i D(i)$ の要素です。各射 $u \colon i \to j$ に対して 1 つの係数 $D(j)$ を使用して、方程式を 2 番目の積の 2 つの要素間の 1 つの方程式にまとめることができます。この場合、互換性のあるファミリのセットがイコライザーになります。どの圏の製品やイコライザーでも同じ構造が機能します。

::: theorem thm:lim-products-equalizers (製品とイコライザーによる制限)
$\mathcal{C}$ を、セットによってインデックス付けされたファミリーのすべての製品とすべてのイコライザーを含むカテゴリとします。これで$\mathcal{C}$は完成です。より正確には、$D \colon J \to \mathcal{C}$ を $J$ が小さい図とし、
$$ s, t \colon \prod_{i} D(i) \to \prod_{u \colon i \to j} D(j) $$
$J$ の各射 $u \colon i \to j$ に対する $\pi_u \circ s = \pi_j$ と $\pi_u \circ t = D(u) \circ \pi_i$ の射になります。ここで、$\pi$ は 2 つの製品の予測を示します。 $e \colon L \to \prod_i D(i)$ が $s$ と $t$ のイコライザーである場合、射 $p_i = \pi_i \circ e$ を持つ $L$ は $D$ の制限となります。 $\mathcal{C}$ に有限の積とイコライザーがある場合、有限の制限があります。
:::

::: proof
射 $s$ および $t$ は、2 番目の積の特性によって、一度に 1 成分ずつ存在します。最初の積は $J$ のオブジェクトのセットによってインデックス付けされ、2 番目の積はその射のセットによってインデックス付けされます。 $J$ は小さいため、これらはセットです。

射 $p_i$ は円錐を形成します。 $u \colon i \to j$の場合、
$$ D(u) \circ p_i = D(u) \circ \pi_i \circ e = \pi_u \circ t \circ e = \pi_u \circ s \circ e = \pi_j \circ e = p_j . $$

$(T, q)$ を $D$ 上の円錐とします。最初の製品の特性により、すべての $i$ に対して、$\pi_i \circ h = q_i$ を持つ $h \colon T \to \prod_i D(i)$ が 1 つだけ存在します。 $u \colon i \to j$ごとに、
$$ \pi_u \circ s \circ h = q_j = D(u) \circ q_i = \pi_u \circ t \circ h . $$
同じコンポーネントを持つ積への 2 つの射は等しいため、$s \circ h = t \circ h$ となります。したがって、$e \circ m = h$ を持つ $m \colon T \to L$ が 1 つだけ存在し、次に $p_i \circ m = \pi_i \circ h = q_i$ が存在します。

一意性を維持するために、$m' \colon T \to L$ がすべての $i$ に対して $p_i \circ m' = q_i$ を満たすようにします。次に、$e \circ m'$ にはコンポーネント $q_i$ があるため、$e \circ m' = h$ になります。 $e$ は単型なので、$m' = m$。有限図の場合、両方の積は有限であり、これが最後の主張を証明します。
:::

::: lean thm:lim-products-equalizers
:::

@fig:lim-construction は 2 つの平行射を描画します。

::: figure fig:lim-construction {fig=f6-lim-construction width=0.8}
積間の 2 つの射のイコライザーとしての制限。ダイアグラム $D \colon J \to \mathcal{C}$ の場合、リミット $L$ は $s, t \colon \prod_i D(i) \to \prod_{u \colon i \to j} D(j)$ のイコライザー $e$ です。 $u \colon i \to j$ における $s$ の成分は $D(j)$ への投影であり、$u$ における $t$ の成分は $D(i)$ への投影後の $D(u)$ となります。プログラムは、cospan と並列ペアのそれぞれについて有限セットの $300$ ランダム ダイアグラムを取得します。互換性のあるファミリのセットおよびこのイコライザーとして制限を計算し、2 つのセットが等しいことを確認します。
:::

二重ステートメントは境界を構築します。すべての余積とすべての等化器を含むカテゴリは余完全であり、$\operatorname{colim} D$ は 2 つの射 $\coprod_{u \colon i \to j} D(i) \to \coprod_i D(i)$ の等化器です。 $u \colon i \to j$ の加数では、最初に $D(i)$ が含まれ、2 番目に $\iota_j \circ D(u)$ が含まれます。 $\mathsf{Set}$ では、これは @prop:lim-set の商です。

パッケージ `finlim` の関数 `ByEqualizer` は証明に従います。セット $D(i)$ の積を実行し、2 つのタプル $s(x)$ と $t(x)$ を計算し、それらが等しい場合は $x$ を保持します。

```go file=examples/F6/finlim/finlim.go region=byequalizer
for _, x := range Tuples(d.Size) { // the product over the objects
    s := make([]int, C.Morphisms())
    t := make([]int, C.Morphisms())
    for f := range C.Src { // one entry for each morphism f: i → j
        s[f] = x[C.Tgt[f]]
        t[f] = d.Map[f][x[C.Src[f]]]
    }
    if equal(s, t) {
        out = append(out, x)
    }
}
```

テスト `TestByEqualizer` は、並列ペア、コスパン、タワー $X_2 \to X_1 \to X_0$ のそれぞれについて $200$ ランダム ダイアグラムを取得します。 `ByEqualizer` と `Limit` が同じファミリーを返すかどうかをチェックします。 $J$ の恒等式は 2 番目の積にも因数を与えますが、方程式 $x_i = x_i$ は常に成り立ちます。

## どのカテゴリが完了しているか

::: theorem thm:lim-top (空間の限界と限界)
カテゴリ $\mathsf{Top}$ は完全かつ共完全です。 $D \colon J \to \mathsf{Top}$ を $J$ が小さいダイアグラムとし、$(L, p)$ と $(S, s)$ を基礎となるセット (@prop:lim-set) の $\mathsf{Set}$ における極限とコリミットとします。 $L$ にマップ $p_i$ の初期トポロジを与え、$S$ にマップ $s_i$ の最終トポロジを与えます。この場合、$(L, p)$ は限界であり、$(S, s)$ は $\mathsf{Top}$ における $D$ の限界です。
:::

::: proof
[[initial-topology|initial topology]] では、各 $p_i$ は連続しているため、$(L, p)$ は $\mathsf{Top}$ の円錐になります。 $(T, t)$ を連続マップの円錐とします。その基礎となる集合の円錐は、$p_i \circ m = t_i$ を含む 1 つのマップ $m$ によって $L$ を因数分解します。各 $p_i \circ m$ は連続しているため、初期トポロジ (G1、@thm:tmap-initial-universal) の特性により、$m$ も連続しています。したがって、$m$ は、円錐を因数分解する $\mathsf{Top}$ の 1 つの射です。

コリミットの場合は、[[final-topology|final topology]] と同じです。 $S$ からのマップは、$s_i$ との各コンポジットが連続している場合 (G1、@thm:tmap-final-universal)、正確に連続しています。
:::

::: lean thm:lim-top
:::

製品の場合、投影の初期トポロジが製品トポロジです。イコライザーの場合、それは部分空間トポロジーであり、コイコライザーの場合、1 つのマップの最終的なトポロジーは商トポロジーです。したがって、@thm:lim-top には、前のセクションで使用した G1 の 3 つのユニバーサル プロパティが含まれています。

代数範疇は、@thm:lim-products-equalizers とその双対から続きます。

1. *セット。* $\mathsf{Set}$ は、@prop:lim-set によって完全かつ共完全です。
2. *グループ* $\mathsf{Grp}$にはファミリーの製品(直積、座標による演算)とイコライザー(@ex:lim-equalizers)があり、完成です。 @ex:lim-coproducts の無料製品は、$\coprod_i G_i$ の要素をジェネレーターとして備え、$(G_i)$ ファミリでも機能します。 @ex:lim-coequalizers のコイコライザーを使用すると、$\mathsf{Grp}$ はココンプリートになります。
3. *Abelian グループとモジュール。* $\mathsf{Ab}$ と $\mathsf{Mod}_R$ にはプロダクトとカーネルがあり、完全です。それらの余積は直接和、有限個の非ゼロ項を持つ族、およびそれらの等化器は商 $B / \operatorname{im}(f - g)$ です。したがって、それらは共完全です。
4. *リング* $\mathsf{Ring}$と$\mathsf{CRing}$にはプロダクトとイコライザーがあり、完全です。それらは共完全でもあります。 $\mathsf{CRing}$ では、$A$ と $B$ の余積はテンソル積 $A \otimes_{\mathbb{Z}} B$ (@exr:lim-cring-coproduct) です。非可換環の余積は構築しません。

## ポーズ

ポセットのカテゴリでは、2 つのオブジェクト間には射が最大 1 つあるため、すべての図は可換です。したがって、限界と限界は限界です。すべてのサブセットに最小上限と最大下限がある場合、ポセットは完全な格子であることを思い出してください。

::: proposition prop:lim-complete-lattice (Complete posets are complete lattices) {lean="none: this library has only some of the implications, not the equivalence of the four statements"}
カテゴリとしては、$P$ をポーズセットとします。以下は同等です。

1. $P$が完成しました。
2. $P$ のすべてのサブセットには最大の下限があります。
3. $P$ は完全な格子です。
4. $P$ は共完全です。
:::

::: proof
頂点 $t$ を持つダイアグラム $D \colon J \to P$ 上の円錐は、$t$ が値 $\{D(i)\}$ のセットの下限であるときに存在し、一意になります。 $t$ から $t'$ までの錐体の射は、まさに $t \le t'$ のときに存在します。したがって、$D$ の制限は、一連の値の最大の下限となります。各サブセット $A \subseteq P$ は、$A$ 上の離散図の値のセットです。したがって、1 と 2 は同等です。

2 を仮定します。$A \subseteq P$ とし、$U$ をその上限のセットとします。 $b$ を $U$ の最大下限とします。各 $a \in A$ は $U$ の下限であるため、$a \le b$、$b$ は $A$ の上限です。 $A$ の各上限 $c$ は $U$ 内にあるため、$b \le c$ になります。したがって、$b$ は $A$ の最小上限であり、3 が成立します。条件 3 は定義上 2 を意味します。二重引数は、コリミットが最小上限であるため、3 と 4 が同等であることを示しています。
:::

包含によって順序付けられたセットのサブセットは、境界として交差と和集合を持つ完全な格子を形成します。空間の開いた集合も完全な格子を形成しますが、その最大の下限は交差部分ではなく交差部分の内部になります。 $\mathbb{R}$ 自体には最大下限がないため、ポセット $\mathbb{R}$ は完全ではありません。 $\mathbb{R}$ の [[least-upper-bound|least upperbound]] プロパティにより、延長線 $[-\infty, \infty]$ が完成します。

## フィールド

代数のすべての圏に限界があるわけではありません。環準同型を射として、体の範疇を考えてみましょう。体の環準同型 $f \colon K \to K'$ は、そのカーネルが $1$ を含まない $K$ のイデアルであるため、単射的であり、したがって $\{0\}$ になります。したがって、$f$ は $K$ の [[prime-field|prime field]] を $K'$ の素体に送信し、$K$ と $K'$ は同じ特性を持ちます。

::: proposition prop:lim-fields (フィールドには制限がほとんどありません)
フィールドのカテゴリには、$\mathbb{F}_2$ と $\mathbb{F}_3$ の積、$\mathbb{F}_2$ と $\mathbb{F}_3$ の余積、初期オブジェクトと終端オブジェクトはありません。
:::

::: proof
$\mathbb{F}_2$ と $\mathbb{F}_3$ の積 $P$ は、射 $P \to \mathbb{F}_2$ と $P \to \mathbb{F}_3$ を持ちます。つまり、$P$の特性は$2$であり、$3$ということはあり得ません。余積には $\mathbb{F}_2$ と $\mathbb{F}_3$ からの射が必要ですが、同様に失敗します。初期オブジェクトには $\mathbb{F}_2$ への射、もう 1 つは $\mathbb{F}_3$ への射があり、終端オブジェクトにはそれぞれの射があり、これもまた失敗します。
:::

::: lean prop:lim-fields
:::

1 つの特性 $p$ のフィールドのカテゴリには、初期オブジェクトである素数フィールド $\mathbb{F}_p$ (または $p = 0$ の場合は $\mathbb{Q}$) があります。まだ製品がほとんどありません。@exr:lim-fields-square は、$\mathbb{F}_4$ と $\mathbb{F}_4$ に製品がないことを示しています。問題は、フィールドに適切な商がなく、2 つのフィールドの積がフィールドではないことです。完全なサブカテゴリとしてフィールドを含むカテゴリ $\mathsf{CRing}$ にはすべての制限があり、製品 $\mathbb{F}_2 \times \mathbb{F}_3$ にはフィールドではないリング $\mathbb{Z}/6$ があります。

::: check chk:lim-construction
1. @thm:lim-products-equalizers を $\mathsf{Set}$ の並列ペア $f, g \colon X \to Y$ に適用します。 $s$ と $t$ の 2 つの製品とイコライザーとは何ですか?
2. $\mathbb{R}$ の開いたサブセットの格子内の集合 $\{(0, 1), (2, 3)\}$ の最大の下限と最小の上限を見つけます。
3. $K$ が特性 $0$ を持つ場合、体 $\mathbb{Q} \to K$ の準同型が正確に存在することを示します。
:::
