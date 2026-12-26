---
title: 束
---

この節ではカバー上の 2 つの条件によってシーブを定義し、それらを 1 つのイコライザーとして記述します。これは、局所条件を持つ関数が層を形成し、各条件を満たさないプレ層を与え、離散空間、シェルピンスキー空間、および有限空間上の層を記述することを示します。

## 局所性と接着性

開集合 $U$ の [[open-cover|cover]] は、集合 $I$ によってインデックス付けされ、共用体 $U$ を持つ開集合 $U_i$ のファミリーです。セクション $s_i \in F(U_i)$ のファミリーは、@eq:shv-compatible のように、すべての $i, j \in I$ に対して $s_i|_{U_i \cap U_j} = s_j|_{U_i \cap U_j}$ を使用する場合に互換性があります。

::: definition def:shv-sheaf (束)
空間 $X$ 上のプレシーフ $F$ は、各開集合 $U$ および開集合 $U_i$ による $U$ の各カバーの場合、**シーフ**です。

1. (局所性) 各 $i$ の $s|_{U_i} = t|_{U_i}$ を持つ 2 つのセクション $s, t \in F(U)$ は等しい。
2. (接着) 互換性のある各ファミリー $s_i \in F(U_i)$ には、$i$ ごとに $s \in F(U)$ と $s|_{U_i} = s_i$ のセクションがあります。

2 番目の条件は **接着公理** です。 $X$ の層は、$\mathsf{PSh}(X)$ の完全なサブカテゴリ $\mathsf{Sh}(X)$ を形成します。アーベル群の束は、集合の束であるアーベル群の前束です。
:::

::: lean def:shv-sheaf
:::

局所性により、接着公理のセクション $s$ が固有になります。空のセットには空のカバーがあり、$I = \varnothing$ が付いています。これには、互換性のある空のファミリーが 1 つだけあります。したがって、局所性は $F(\varnothing)$ が最大 1 つの要素を持っていることを示し、接着は少なくとも 1 つの要素を持っていることを示します。束は$F(\varnothing)$が1点セットとなります。

$U$ 自体を含むカバーには条件はありません。 $U_k = U$ の場合、$s|_{U_k} = s$ となるため、局所性が成立します。 $s_k|_{U_i} = s_k|_{U_k \cap U_i} = s_i|_{U_k \cap U_i} = s_i$ 以降、互換性のあるファミリーは $s = s_k$ に接着されます。

## イコライザー

$U$のカバーをオープンセット$U_i$で固定します。 $e$ でセクションを各 $U_i$ に制限し、$p$ と $q$ でファミリーの $i$ 番目と $j$ 番目のエントリを $U_i \cap U_j$ に制限します。
$$ F(U) \xrightarrow{e} \prod_{i \in I} F(U_i) \rightrightarrows \prod_{(i, j) \in I \times I} F(U_i \cap U_j) , \qquad p((s_k)_k)_{ij} = s_i|_{U_i \cap U_j} , \quad q((s_k)_k)_{ij} = s_j|_{U_i \cap U_j} . $$ {#eq:shv-イコライザー}

::: theorem thm:shv-equalizer (イコライザーとしての束の状態)
$X$ 上のプレシーフ $F$ は、各オープン セットの各カバーについて、@eq:shv-equalizer のマップ $e$ が $p$ および $q$ (@def:lim-equalizer) のイコライザーである場合に正確にシーフになります。
:::

::: proof
@eq:shv-restriction、$p(e(s))_{ij} = (s|_{U_i})|_{U_i \cap U_j} = s|_{U_i \cap U_j} = q(e(s))_{ij}$、つまり $p \circ e = q \circ e$ によって。 @prop:lim-set により、$\mathsf{Set}$ の $p$ と $q$ のイコライザーには、互換性のあるファミリーである $t$ と $p(t) = q(t)$ のファミリーのセットが含まれます。したがって、$e$ は、このセットへの全単射である場合、まさにイコライザーになります。表紙に局所性が成立する場合にはまさに単射的であり、接着が成立する場合にはそのイメージは互換性のあるファミリのセットとなる。
:::

::: lean thm:shv-equalizer
:::

@fig:shv-equalizer はイコライザーを描画し、スパン空間上の 1 つのカバーに対してテストします。

::: figure fig:shv-equalizer {fig=f6-shv-equalizer width=0.95}
イコライザーとしての束の状態。左: オープン セット $U_i$ による $U$ のカバーの場合、マップ $e \colon F(U) \to \prod F(U_i)$ はセクションを各 $U_i$ に制限します。 2 つのマップ $p, q \colon \prod F(U_i) \rightrightarrows \prod F(U_i \cap U_j)$ は、$i$ 番目と $j$ 番目のエントリを $U_i \cap U_j$ に制限します。 $F$ は、$e$ が各カバーの $p$ と $q$ のイコライザーである場合の束です。右: スパンスペースの $\{a\}$ と $\{b\}$ による $\{a, b\}$ のカバー。 $\{a\} \cap \{b\} = \varnothing$ 以降、すべての $4$ ペアは互換性があります。開いたサブセットのプレシーフ $F$ の場合、$e$ はそれらに対する全単射です。値 $\{0, 1\}$ を持つ定数プレシーフ $P$ の場合、$e$ は、$2$ ペア $(0, 0)$ および $(1, 1)$ のみにヒットします。
:::

アーベル群から集合への忘却関手は右随伴なのでイコライザ (@thm:adj-preserves-limits) が保存され、全単射準同型は同型です。したがって、アーベル群のプレシーフは、ダイアグラム @eq:shv-equalizer がアーベル群のイコライザーである場合にまさに束になります。

## 関数の層

::: proposition prop:shv-continuous (マップとセクションの層)
$X$ と $Y$ はスペースとします。 $X$ 上の連続マップのプレシーフ $C(-, Y)$ がシーフです。連続マップ $p \colon E \to X$ の場合、$p$ のセクションのプレシーフ $\Gamma(-, p)$ がシーフになります。 $\mathbb{R}$ 上の微分可能関数のプレシーフ $D$ がシーフです。
:::

::: proof
各 $U_i$ で一致する $U$ 上の 2 つの地図は、$U$ の各点で一致するため、局所性が成立します。連続マップ $s_i \colon U_i \to Y$ の互換性のあるファミリーの場合、$x \in U_i$ を持つ $i$ を $s(x) = s_i(x)$ にします。互換性により、これは $i$ から独立します。開セット $W \subseteq Y$ の場合、プリイメージ $s^{-1}(W)$ は開セット $s_i^{-1}(W)$ の和集合であるため、$s$ は連続です (@def:mcont-continuous)。各 $s_i$ が $p$、$p(s(x)) = p(s_i(x)) = x$ のセクションである場合、$s$ がセクションになります。各 $s_i$ が微分可能である場合、$s$ は $x$ を中心とする開集合 $U_i$ 上の $s_i$ と一致するため、$s$ は $x$ で $s'(x) = s_i'(x)$ と微分​​可能です。
:::

::: lean prop:shv-continuous
:::

開いたサブセットのプレシーフ $O$ は $C(-, S)$ と同型なので、シーフです。同じ証明が、局所条件によって切り出される関数の各クラス (滑らかな関数、$\mathbb{C}$ の開集合上の正則関数、および微分方程式の解) に対して機能します。

::: example ex:shv-non-sheaves (シーブではないプレシーブ)
1. *有界関数。* $\mathbb{R}$ 上の有界連続関数の前層 $B$ については、そのセクションが関数であるため、局所性が保持されます。 $\mathbb{R}$のカバーは@fig:shv-openingの間隔$(n - 1, n + 1)$で接着に失敗します。
2. *定数* $|A| \ge 2$ とします。 $\mathbb{R}$ で、$U = (0, 1) \cup (2, 3)$ を 2 つの間隔でカバーし、それらの上の $P_A$ のセクション $a \ne b$ を選択します。重複部分が空で、$P_A(\varnothing)$ がポイントであるため、このファミリーは互換性があります。 $P_A(U) = A$ の要素は両方に制限されていないため、接着は失敗します。スパン空間では、$\{a\}$ と $\{b\}$ による $\{a, b\}$ のカバーも、@fig:shv-equalizer と同様に失敗します。
3. *セクションが多すぎます。* 離散空間 $\{p, q\}$ 上で、$F(\{p, q\}) = \{0, 1\}$ と $F$ を他の開集合上の点にします。接着は成立しますが、$0$ と $1$ には同じ制限があるため、$\{p\}$ と $\{q\}$ によるカバーの局所性は失敗します。
:::

$P_A(\varnothing)$ が $A$ と $|A| \ne 1$ である場合、空のカバーだけでは $P_A$ が束になることができなくなります。 $P_A$ が $\varnothing$ に点を持つ束であるかどうかは、接続された開集合によって決まります。

::: proposition prop:shv-constant-connected (When the constant presheaf is a sheaf) {lean="none: the gluing of compatible constant families over a connected open set by a clopen argument and the converse with two disjoint open sets, with the constant presheaf as a functor on open sets, take over 150 lines"}
$|A| \ge 2$ にしましょう。 $X$ 上の定数プレシーフ $P_A$ は、$X$ の空ではない各開いたセットが [[top-connected-space|connected]] である場合に正確にシーフになります。
:::

::: proof
空でない各オープンセットが接続されていると仮定し、$(a_i)$ を $U \ne \varnothing$ のカバーの互換ファミリとします。 $U_i \cap U_j \ne \varnothing$ のときにリンクされた $i$ と $j$ を呼び出して、$a_i = a_j$ にし、リンクされたインデックスをクラスに結合します。 1 つのクラスの $U_i$ の共用体と他のすべてのクラスの $U_i$ の共用体はオープンで互いに素であるため、$U$ を接続すると、1 つのクラスの空ではないセット $U_i$ が得られます。したがって、$U_i \ne \varnothing$ を含むすべての $a_i$ は 1 つの $a \in A$ に等しく、これによりそれらが接着されます。 $P_A(U) \to P_A(U_i)$ は $U_i \ne \varnothing$ の ID であるため、局所性が保持されます。逆に、$U = V \cup W$ と $V$ および $W$ が開いており、互いに素で空ではない場合、$V$ および $W$ 上の 2 つの要素 $a \ne b$ は、接着しない互換性のあるファミリーを形成します。
:::

## 狭いスペースのシーブ

離散空間では、層条件によってすべてが点に還元されます。

::: proposition prop:shv-discrete (Sheaves on a discrete space) {lean="none: the equivalence between sheaves on a discrete space and families of sets, with the product formula from unique gluing, is long"}
$X$ を離散空間とする。一点集合への制限により、$\mathsf{Sh}(X)$ から集合 $(A_x)_{x \in X}$ の族のカテゴリ $\mathsf{Set}^X$ への等価性が与えられ、束は $F(U) \cong \prod_{x \in U} F(\{x\})$ を持ちます。
:::

::: proof
$U$ をポイントでカバーします。個別のポイントには空の交差点があり、$F(\varnothing)$ はポイントであるため、各ファミリには互換性があります。このカバーの束の状態は、$F(U) \to \prod_{x \in U} F(\{x\})$ が全単射であることを示しています。層の射 $\varphi$ は、そのコンポーネント $\varphi_{\{x\}}$ によって、自然性と局所性によって固定され、マップ $A_x \to B_x$ のファミリーは射 $\prod_{x \in U} A_x \to \prod_{x \in U} B_x$ を与えます。逆に、制限マップとして投影を備えたプレシーフ $U \mapsto \prod_{x \in U} A_x$ はシーフです。カバー上のファミリーは、オーバーラップの点で一致する場合に正確に互換性があります。
:::

シェルピンスキー空間では、点 $0$ は開集合 $S$ 内にのみ存在するため、$S$ の各カバーには $S$ が含まれます。 $\{1\}$ の各カバーには $\{1\}$ が含まれています。セット全体を含むカバーには条件がないため、$\varnothing$ の空のカバーのみがカウントされます。

::: proposition prop:shv-sierpinski (Sheaves on the Sierpiński space) {lean="none: the sheaf condition on the Sierpiński space and the equivalence with the category of arrows between sets are long"}
シェルピンスキー空間 $S$ 上のプレシーフ $F$ は、まさに $F(\varnothing)$ が点であるときのシーフです。したがって、$S$ 上の束は集合 $F(S) \to F(\{1\})$ の写像であり、$\mathsf{Sh}(S)$ は可換平方を射として持つ集合の写像の圏に相当します。
:::

プログラムはこれを裏付けています。これは、セットに $1$ または $2$ 要素がある $S$ 上の $36$ プレシーブをリストし、その中から $8$ シーブ、つまり 1 点セット $F(\varnothing)$ を持つプレシーブを検索します。

有限空間上では、各点 $x$ は最小の開集合 $U_x$ を持ち、各開集合 $U$ は集合 $U_x$ と $x \in U$ でカバーされます。このカバーの束の状態はすでに $F(U)$ に修正されています。

::: proposition prop:shv-finite (Sheaves on a finite space) {lean="none: sheaves on a finite space are functors on the least open sets of the points, and both directions and the extension are long"}
$X$ を有限空間とし、$F$ を $X$ 上の束とします。開いたセット $U$ ごとに、マップ $s \mapsto (s|_{U_x})_{x \in U}$ は、$F(U)$ から、すべての $y \in U_x$ に対する $s_x \in F(U_x)$ および $s_x|_{U_y} = s_y$ を含むファミリー $(s_x)_{x \in U}$ のセットへの全単射です。包含を含む集合 $U_x$ 上の各関手は、このようにして束に拡張されます。
:::

::: proof
束の状態により、$F(U)$ は、セット $U_x$ によるカバーの互換性のあるファミリと全単射されます。 $y \in U_x$ の場合は $U_y \subseteq U_x$ となるため、$U_x \cap U_y = U_y$ での互換性により $s_x|_{U_y} = s_y$ になります。逆に、ファミリーがこの条件を満たす場合、$U_x \cap U_y$ はセット $U_z \subseteq U_x \cap U_y$ によってカバーされます。そこには $s_x|_{U_z} = s_z = s_y|_{U_z}$ があるため、地域性により $U_x \cap U_y$ との互換性が得られます。 2 番目のクレームでは、エントリの忘れによる制限付きで、$F(U)$ をこれらのファミリのセットとして定義します。重なり合うことに同意するカバー上のファミリーは、各点で同意するため、1 つのファミリーに接着されます。 $U_x$ では、ファミリーは $x$ のエントリによって固定されるため、新しい束はセット $U_x$ で指定された値を持ちます。
:::

したがって、$F(U)$ は、$x \in U$ に対するセット $F(U_x)$ の制限です。束は、$\mathsf{Open}(X)^{\mathrm{op}}$ への包含に沿ったセット $U_x$ の値の右 Kan 拡張 (@def:kan-right) です。

::: example ex:shv-span (スパン空間上のシーブ)
スパン空間では、$U_a = \{a\}$、$U_b = \{b\}$、$U_c = X$。 @prop:shv-finite により、束は 2 つの制限マップ $F(\{a\}) \leftarrow F(X) \to F(\{b\})$、セットのスパン、および $F(\{a, b\}) \cong F(\{a\}) \times F(\{b\})$ によって与えられます。 @fig:shv-presheaf のプレシーフ $O$ には $|O(\{a, b\})| = 4 = 2 \cdot 2$ があります。プログラムは、セットに $1$ または $2$ 要素があり、そのうちの $26$ がシーブである $904$ プレシーブをリストします。
:::

## 束の状態を確認する

有限空間では、プログラムはすべてのカバーをテストできます。関数 `Covers` は、和集合 $U$ を含む $U$ の開いたサブセットのセットをリストし、関数 `Families` は、一度に 1 つのエントリを選択することによって、カバーの互換性のあるファミリをリストします。

::: algorithm alg:shv-check (有限空間上の束の状態を確認する)
1. 各オープン セット $U$ およびオープン セット $U_1, \dots, U_k$ による $U$ の各カバー
2. | $s \in F(U)$ ごとに、ファミリー $(s|_{U_1}, \dots, s|_{U_k})$ を計算します。
3. | 2 つのセクションが同じファミリーを示す場合、局所性が失敗したことを報告します
4. |互換性のあるファミリをリストし、重複部分で $s_1, \dots, s_{i-1}$ と一致するように $s_i \in F(U_i)$ を選択します
5. |互換性のあるファミリがセクションよりも多い場合は、接着が失敗したことを報告します
6. $F$ が束であることを報告します
:::

::: lean alg:shv-check
:::

```go file=examples/F6/sheaf/sheaf.go region=check
seen := map[string]bool{}
for x := 0; x < p.Size[p.Index(u)]; x++ {
    key := make([]int, len(cover))
    for i, v := range cover {
        key[i] = p.Restrict(u, v, x)
    }
    if seen[fmt.Sprint(key)] {
        ok, why = false, fmt.Sprintf("locality fails for the cover %b of %b", cover, u)
        return false
    }
    seen[fmt.Sprint(key)] = true
}
if fams := p.Families(cover); len(fams) != len(seen) {
    ok, why = false, fmt.Sprintf("gluing fails for the cover %b of %b", cover, u)
    return false
}
```

@thm:shv-equalizer の証明により、ライン 2 のファミリーは互換性があります。したがって、それらが個別であり、互換性のあるファミリと同じ数である場合、$e$ は互換性のあるファミリへの全単射となります。 $m$ オープン サブセットを含むオープン セットには最大でも $2^m$ カバーがあり、スパン スペースには全部で $32$ カバーがあります。 @prop:shv-finite では、セット $U_x$ によるカバーで束として十分ですが、プログラムは定義に従ってすべてのカバーをテストします。

このプログラムは、$3$ ポイント上のすべての $29$ トポロジの @prop:shv-constant-connected もチェックします。値 $\{0, 1\}$ を持つ定数 presheaf は、そのうちの $16$ 上の束であり、まさに空ではない各開集合が接続されているものです。

::: check chk:shv-sheaves
1. 定数関数のプレシーフは $\mathbb{R}$ 上の $\mathbb{R} \to \mathbb{R}$ で、点は $\varnothing$ 上にあり、空間 $\mathbb{R}$ 上のシーフですか?
2. シェルピンスキー空間では、$F(S) = \{0, 1\}$、$F(\{1\}) = \{0\}$、$F(\varnothing) = \{0\}$ は束ですか?
3. スパン空間上で、$|F(\{a\})| = 2$ と $|F(\{b\})| = 3$ を持つ束に対して、$F(\{a, b\})$ はいくつの要素を持ちますか?
:::
