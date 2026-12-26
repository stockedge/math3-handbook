---
title: スペースのプレシーブ
---

このセクションでは、位相空間上のプレシーブを、その開集合のカテゴリ上のプレシーブとして定義します。これは、関数、定数、セクション、および開いたサブセットのプレシーブを与え、プログラム内の有限空間にプレシーブを保存します。

## オープンセットの圏

スペースのオープン セットは包含によって順序付けされ、順序はカテゴリ (@ex:cat-preorder-category) です。

::: definition def:shv-open-sets (オープンセットのカテゴリ)
$X$ を [[位相空間|位相空間]] とします。 **開集合のカテゴリ** $\mathsf{Open}(X)$ には、オブジェクトとして $X$ の開集合があり、$U \subseteq V$ の場合は射 $U \to V$ が 1 つだけあり、それ以外の場合は何もありません。
:::

::: lean def:shv-open-sets
:::

構成は包含の推移性であり、$U$の正体は$U \subseteq U$です。空のセットは初期オブジェクトであり、$X$ は終端オブジェクトです。 2 つの開集合 $U$ と $V$ には、積 $U \cap V$ と余積 $U \cup V$ があります。これは、開集合が $U \cap V$ 内にある場合は正確に両方の中にあり、$U \cup V$ を含む場合は正確に両方が含まれるためです。

::: example ex:shv-open-sets (オープンセットの 3 つのカテゴリ)
1. *行。* $\mathsf{Open}(\mathbb{R})$ には射 $(0, 1) \to (0, 2) \to \mathbb{R}$ がありますが、$(0, 2)$ から $(0, 1)$ には射はありません。開集合の各族には共積、つまり和集合があります。区間 $(-1/n, 1/n)$ には開いていない交差 $\{0\}$ があり、$\mathsf{Open}(\mathbb{R})$ での積は $\varnothing$ で、すべての区間内で最大の開いた集合になります。
2. *離散空間。* 離散空間 $\{p, q\}$ の場合、各サブセットはオープンであるため、$\mathsf{Open}(\{p, q\})$ は冪集合のカテゴリになります。これには、$4$ オブジェクトと $9$ 射があり、各ペア $U \subseteq V$ に 1 つずつ含まれています。
3. *シェルピンスキー空間。* 開集合 $\varnothing$、$\{1\}$、および $S$ (@ex:tmap-sierpinski) を含む空間 $S = \{0, 1\}$ には、$3$ オブジェクトと $6$ 射を含むカテゴリ $\varnothing \to \{1\} \to S$ があります。
:::

有限空間では、各点 $x$ は最小の開集合 $U_x$ 内にあり、これは $x$ を含む有限個の開集合の交差点です。開いたセットは、セット $U_x$ の和集合になります。 *スパン空間*は、オープンセット $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$、および $X$ を含むセット $X = \{a, b, c\}$、つまり、$U_a = \{a\}$、$U_b = \{b\}$、および $U_c = X$ です。 @fig:shv-open-sets は、オープン セットのカテゴリでそれを描画します。このスペースの名前は @prop:shv-finite に由来しており、その束がセットのスパンであることが判明します。

::: figure fig:shv-open-sets {fig=f6-shv-open-sets width=0.95}
スパン空間とその開集合のカテゴリ。左: セット $X = \{a, b, c\}$ とオープン セット $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$、および $X$。 $c$ を含む最小のオープン セットは $X$ です。右: カテゴリ $\mathsf{Open}(X)$。各包含 $U \subseteq V$ に 1 つの矢印 $U \to V$ が付いています。この図では、複合ではない $5$ の矢印を描画しています。 $5$ 恒等式と $4$ 合成では、$14$ 射が存在します。
:::

## プレシーブ

::: definition def:shv-presheaf (空間上のプレシーフ)
空間 $X$ 上のプレシーフは、$\mathsf{Open}(X)$ (@def:yon-presheaf) 上の [[presheaf|presheaf]]、関手 $F \colon \mathsf{Open}(X)^{\mathrm{op}} \to \mathsf{Set}$ です。要素 $s \in F(U)$ は、$U$ 上の **プレシーフ** $F$ のセクションであり、$F(X)$ の要素はグローバル セクションです。オープン セット $V \subseteq U$ の場合、マップ $F(U) \to F(V)$ は **制限マップ**で、$s \mapsto s|_V$ と書かれます。プレシーブの射 $\varphi \colon F \to G$ は自然な変換です。 $X$ のプレシーブは、カテゴリ $\mathsf{PSh}(X)$ を形成します。
:::

::: lean def:shv-presheaf
:::

$\mathsf{Open}(X)$ は 2 つのオブジェクト間に射が最大 1 つしかないため、関手公理は次のことのみを示します。
$$ s|_U = s , \qquad (s|_V)|_W = s|_W \quad \text{for } W \subseteq V \subseteq U . $$ {#eq:shv-制限}
射 $\varphi$ は各開集合 $U$ に対して写像 $\varphi_U \colon F(U) \to G(U)$ を持ち、自然性は $\varphi_U(s)|_V = \varphi_V(s|_V)$ といいます。 @thm:fnt-componentwise-iso により、各 $\varphi_U$ が全単射の場合、$\varphi$ は正確に同型写像になります。アーベル群のプレシーフには、制限マップとしてアーベル群 $F(U)$ と群準同型があります。リングまたはベクトル空間のプレシーブも同じ方法で定義されます。

::: example ex:shv-presheaves (関数、定数、セクションのプレシーブ)
1. *連続マップ。* 空間 $Y$ の場合、マップの制限付きで、$C(U, Y)$ を連続マップ $U \to Y$ (@def:tmap-continuous) のセットとします。 2 回制限することは 1 回制限することになるため、関手公理が成り立ちます。 $Y = \mathbb{R}$ の場合、これは @sec:shv-opening のプレシーフ $C$、リングのプレシーフです。微分可能関数も同様に $\mathbb{R}$ 上にプレシーフ $D$ を形成します。
2. *定数。* 集合 $A$ の場合、定数プレシーフ $P_A$ には、空ではない開集合 $U$ および 1 点集合 $P_A(\varnothing)$ ごとに $P_A(U) = A$ があります。その制限マップは、空ではない開セット間の恒等マップであり、$P_A(\varnothing)$ への唯一のマップです。
3. *マップのセクション* 連続マップ $p \colon E \to X$ の場合、$\Gamma(U, p)$ を、各 $x \in U$ の連続マップ $s \colon U \to E$ と $p(s(x)) = x$ のセットとします。これらは、$U$ 上の $p$ のセクションであり、セクションという単語に意味を与えます。投影 $p \colon X \times Y \to X$ の場合、$U$ 上のセクションは、ちょうど 1 つの連続する $g \colon U \to Y$ に対して $x \mapsto (x, g(x))$、つまり $\Gamma(-, p) \cong C(-, Y)$ になります。
:::

次のインスタンスのプレシーフには有限空間上の有限セットがあるため、プログラムはそれを格納できます。 $O(U)$ を、制限 $W \mapsto W \cap V$ を伴う開集合 $W \subseteq U$ の集合とする。 $W' \subseteq V$ の $W \cap U = W$ および $(W \cap V) \cap W' = W \cap W'$ 以来、関手公理が成り立ちます。 @prop:yon-sierpinski により、シェルピンスキー空間への連続写像 $\chi \colon U \to S$ は、開集合 $\chi^{-1}(1)$ に対応します。制約 $\chi|_V$ は $\chi^{-1}(1) \cap V$ に対応するため、これらの全単射は同型 $C(-, S) \cong O$ を形成します。 @fig:shv-presheaf は、スパン空間上に $O$ を描画します。

::: figure fig:shv-presheaf {fig=f6-shv-presheaf width=0.95}
スパン空間上の開いたサブセットのプレシーフ。左: $F(U)$ を含むプレシーフ $F$、オープン セットのセット $W \subseteq U$、および $V \subseteq U$ の制限 $W \mapsto W \cap V$。矢印は包含物に対して $F(U)$ から $F(V)$ を指しており、セットには $1$、$2$、$2$、$4$、および $5$ 要素があります。右: 制限 $F(X) \to F(\{a, b\})$ は、$5$ オープン セット $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$、$X$ を $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$、$\{a, b\}$ に送信します。
:::

プレシーブの形態は、開集合ごとに開集合として機能し、制限付きで交換するマップから得られます。

::: example ex:shv-morphisms (プレシーブの変形)
1. 連続写像 $g \colon Y \to Y'$ は、成分 $h \mapsto g \circ h$ を持つ射 $C(-, Y) \to C(-, Y')$ を与えます。 $(g \circ h)|_V = g \circ (h|_V)$なので当然です。
2. $\mathbb{R}$ では、各微分可能な関数は連続であるため、包含 $D(U) \subseteq C(U)$ は射 $D \to C$ を形成します。導関数は射 $D \to C$ ではありません。微分可能関数の導関数は連続である必要はありません。
3. 離散トポロジを持つ集合 $A$ の場合、値 $a$ を持つ定数マップに $a$ を送るマップ $P_A(U) \to C(U, A)$ は、射 $P_A \to C(-, A)$ を形成します。そのコンポーネントは空ではない開集合に対して単射的です。 $U = (0, 1) \cup (2, 3)$ では、連続マップ $U \to A$ は各間隔で 1 つの値を取る可能性があるため、それらは全射的ではありません。
:::

## 有限空間でのプレシーブ

パッケージ `sheaf` は、G1 (@alg:tsp-count) のパッケージ `finitetop` と同様に、セット $U_x$ による有限空間をビットマスクとして格納します。関数 `Opens` は開集合をリストし、関数 `New` はプレシーフを構築し、関数 `Check` は @eq:shv-restriction をテストします。

::: algorithm alg:shv-presheaf (プレシーフを有限のスペースに保管する)
1. $X$ のオープン セット、各 $x \in U$ の $U$ と $U_x \subseteq U$ のサブセットをリストします。
2. 開いた集合 $U$ ごとに、$F(U)$ を集合 $\{0, \dots, n_U - 1\}$ とします。
3. 開集合の各ペアに対して $V \subseteq U$
4. |制限マップ $F(U) \to F(V)$ をその $n_U$ 値のリストとして保存します
5. $U$ から $U$ までの各マップがアイデンティティであること、および $U$ から $V$、次に $W$ への制限が $U$ から $W$ への制限であることを確認してください。
:::

::: lean alg:shv-presheaf
:::

```go file=examples/F6/sheaf/sheaf.go region=presheaf
for i, u := range p.Opens {
    p.Res[i] = make([][]int, n)
    for j, v := range p.Opens {
        if v&^u != 0 {
            continue // v is not a subset of u
        }
        p.Res[i][j] = make([]int, p.Size[i])
        for x := range p.Res[i][j] {
            p.Res[i][j][x] = res(u, v, x)
        }
    }
}
```

マスク `v&^u` は、$U$ の外側の $V$ の点のセットであるため、$V \subseteq U$ のときは正確にゼロになります。各 $F(U)$ に最大 $n$ 要素を持つ $m$ 開集合の場合、5 行目は $O(m^3 n)$ ステップを実行します。関数 `OpenSubsets` はプレシーフ $O$ を構築し、スパン空間上で @fig:shv-presheaf の $1$、$2$、$2$、$4$、および $5$ 要素のセットを与えます。関数 `Constant` は、$A = \{0, \dots, k - 1\}$ を使用して $P_A$ を構築します。

::: check chk:shv-presheaves
1. $3$ 点上の離散空間 $X$ に対して、$\mathsf{Open}(X)$ には射がいくつありますか?
2. $\varnothing$ を含む、すべてのオープン セット $U$ の $U \mapsto \{0, 1\}$ は、アイデンティティ制限マップを持つプレシーフですか?
3. スパン空間上のプレシーフ $O$ の場合、$W \subseteq X$ を $\{a, b\}$ 上の $\{a\}$ に制限するオープン セットはどれですか?
:::
