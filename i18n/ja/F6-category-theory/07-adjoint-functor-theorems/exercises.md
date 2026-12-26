---
title: 演習
---

::: exercise exr:aft-grp-weakly-initial {level=1}
$U \colon \mathsf{Grp} \to \mathsf{Set}$ を忘却関手とし、$S = \{a\}$ とします。 $(\mathbb{Z}/n, 1)$ と $n \ge 1$ のペアが $(\mathbb{Z}, 1)$ とともに、$S$ での解セットを形成することを示します。 $(S \downarrow U)$ の初期オブジェクトはどれですか?
:::

::: exercise exr:aft-subobjects-count {level=1}
$\mathsf{Grp}$ 内の $\mathbb{Z}/12$ のサブオブジェクトをカウントします。次に、$2$ 点を持つ不連続空間の $\mathsf{Top}$ 内のサブオブジェクトを数えます。
:::

::: exercise exr:aft-interval-coseparator {level=1}
$f, g \colon \{\ast\} \to S^1$ を、値 $1$ および $i$ を持つマップとする。 $h \circ f \ne h \circ g$と連続した$h \colon S^1 \to [0, 1]$を書きます。次に、離散空間 $\{0, 1\}$ が $\mathsf{CHaus}$ の共分離器ではないことを示します。
:::

::: exercise exr:aft-complete-lattice {level=1}
$Q$ を包含順に並べた $\{0, 1\}$ のサブセットとし、$P = \{0 < 1\}$ とします。 $0 \in A$ の場合は $G(A) = 1$、$A \ne \varnothing$ の場合は $G'(A) = 1$、それ以外の場合は値 $0$ とします。 $G$ と $G'$ のどちらがすべての最大下限を保持するかを決定します。左随伴が存在する場合はそれを見つけ、存在しない場合は @alg:aft-poset の失敗を説明します。
:::

::: exercise exr:aft-initial-limit {level=2}
$\mathcal{C}$ をカテゴリとします。オブジェクト $I$ が恒等関手 $1_{\mathcal{C}}$ の極限の頂点であるとき、そのオブジェクトが初期であることを示します。極限 $(L, p)$ からの方向については、射 $p_X \colon L \to X$ の円錐条件を使用して、まず $p_L = 1_L$ を示します。
:::

::: exercise exr:aft-free-ring {level=2}
集合 $T$ によって生成される可換環には最大でも $\max(|T|, \aleph_0)$ 要素があることを示します。 @thm:aft-general から、忘却関手 $\mathsf{CRing} \to \mathsf{Set}$ が左共結合を持つことを推測し、それに名前を付けます。
:::

::: exercise exr:aft-monoid-complete {level=2}
$M$ を、1 つのオブジェクトを持つカテゴリとして、複数の要素を持つモノイドとします。 $M$ が完了していないことを示します。 $M$ が有限の場合、オブジェクトの 2 つのコピーの積が存在しないことを直接示します。 $M$ が無限大の場合、$|M|$ のコピーの積が存在しないことを示します。
:::

::: exercise exr:aft-ab-solution-set {level=2}
$U \colon \mathsf{Ab} \to \mathsf{Set}$ を忘却関手とし、$S = \{a\}$ とします。 $\mathsf{Ab}$ に対する @prop:aft-free-group の証明の明示的な形式に従います。$\Sigma$ を $(H, f)$ と $\mathbb{N}$ のサブセット上のアーベル群である $H$ のペアとし、$P = \prod_{(H, f) \in \Sigma} H$ とし、$p(a) = (f(a))_{(H, f)}$ とします。 $\langle p(a) \rangle \cong \mathbb{Z}$ を表示します。
:::

::: exercise exr:aft-chaus-epi {level=2}
$h = k$ がオンの場合にのみ、$\mathsf{CHaus}$ と $h \circ f = k \circ f$ の射 $f \colon K \to L$ が成り立つことを示します。共分離器 $[0, 1]$ と Urysohn 補題を使用します。
:::

::: exercise exr:aft-commuting-pairs {level=2}
$H \colon \mathsf{Grp} \to \mathsf{Set}$ が $G$ を $a b = b a$ を持つ要素のペア $(a, b)$ のセットに送信するようにします。 $H$ が表現可能であることを @thm:aft-representable で示します。代表的なグループと普遍的な要素を見つけます。
:::

::: exercise exr:aft-weakly-terminal {level=3}
@thm:aft-initial の双対を述べて証明します。弱い終端集合を持つ共完全カテゴリには終端オブジェクトがあります。右随伴物に対する @thm:aft-general の双対を記述します。これを使用して、忘却関手 $\mathsf{Top} \to \mathsf{Set}$ に右随伴があることを示し、それを識別します。
:::

::: exercise exr:aft-small-cocomplete {level=3}
小さな共完全カテゴリが予約注文であることを示します。次に、小さなカテゴリが共完全であるときに完全であること、そして等価に至るまで完全な格子であることを示します。
:::

::: exercise exr:aft-haus-reflective {level=3}
$\mathsf{Haus}$ をハウスドルフ空間の $\mathsf{Top}$ の完全なサブカテゴリとする。 @thm:aft-general を使用して、包含 $\mathsf{Haus} \to \mathsf{Top}$ に左随伴結合があることを示します。 2 つの原点を持つラインの反射、$x \ne 0$ の $(x, 0)$ と $(x, 1)$ を識別する $\mathbb{R} \times \{0, 1\}$ の商を見つけます。
:::

::: exercise exr:aft-ab-coseparator {level=3}
$\mathbb{Q}/\mathbb{Z}$ が $\mathsf{Ab}$ の余セパレータであることを示します。 $A$ の $a \ne 0$ については、まず $a$ でゼロではない準同型 $\langle a \rangle \to \mathbb{Q}/\mathbb{Z}$ を定義します。次に、$\mathbb{Q}/\mathbb{Z}$ の各要素が $n \ge 1$ ごとに $n$ 番目の部分を持つことを使用して、Zorn の補題によってそれを $A$ に拡張します。 @thm:aft-special から、忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ には左随伴結合があることが推測されます。
:::

::: exercise exr:aft-cocomplete {level=4 source=freyd1964}
$\mathcal{A}$ を共分離セットを備えた完全で強力なカテゴリとし、$J$ を小さなカテゴリとします。関手 カテゴリ $\mathcal{A}^J$ が完全であること、および対角関手 $\Delta \colon \mathcal{A} \to \mathcal{A}^J$ が制限を保持していることを示します。 @thm:aft-special から $\mathcal{A}$ が共完全であることを推測します。これを $\mathsf{CHaus}$ に適用し、無限点族の余積を記述します。
:::

::: exercise exr:aft-regular-open {level=4 source=hales1964}
$C = \{0, 1\}^{\mathbb{N}}$ をカントール空間とする。オープンセット $V$ は、クロージャの内部にある場合は正規です。正規の開集合は完全なブール代数 $\operatorname{RO}(C)$ を形成し、その結合の閉包の内側に族の結合が含まれます。 $\operatorname{RO}(C)$ が、集合 $\{x : x_n = 1\}$ の可算集合によって完全なブール代数として生成されることを示します。正確に $2^{\aleph_0}$ 要素があることを示します。 $\mathbb{N}$ に無料の完全なブール代数が存在しないことがなぜこれでまだ示されていないのか、また @thm:aft-gaifman-hales が何を追加するのかを説明してください。
:::

::: exercise exr:aft-compute {level=2 compute=true}
$Q$ を $12$ の約数、$P$ を $6$ の約数 (両方とも割り切れる順に並べたもの) とし、$G(y) = \gcd(y, 6)$ とします。

1. テスト `TestMeets` と同様に、除数を昇順にリストして、`galois.New` を使用して 2 つのポーズセットを構築します。 $G$ が最大の下限を保持していることを手動で確認し、`PreservesMeets` と比較します。
2. @alg:aft-poset から左随伴を手動で計算し、`LeftAdjoint` および `galois.LeftAdjoint` と比較します。
3. `SolutionSet(Sym(4), 1)` および `SolutionSet(Sym(4), 2)` を実行します。各リストには $S_4$ のサブグループがいくつ含まれていますか?また、2 番目のリストの $576$ マップのうちのいくつがすべての $S_4$ を生成しますか?
:::

::: exercise exr:aft-lean {level=2 lean=true}
Mathlib では、`SolutionSetCondition G` は、パラメータであるユニバース `w` に設定されたインデックスを使用して、関手 `G : D ⥤ C` の @def:aft-solution-set の解セット条件を示します。以下では、`SolutionSetCondition.{v} G` は `w` を射のユニバース `v` に設定します。定理 `isRightAdjoint_of_preservesLimits_of_solutionSetCondition` は @thm:aft-general であり、`solutionSetCondition_of_isRightAdjoint` はその逆です。 2 つのステートメントを証明します。

```lean
import Mathlib.CategoryTheory.Adjunction.AdjointFunctorTheorems
open CategoryTheory Limits

universe v u u'

example {C : Type u} [Category.{v} C] {D : Type u'} [Category.{v} D]
    [HasLimits D] (G : D ⥤ C) [PreservesLimits G]
    (hG : SolutionSetCondition.{v} G) : G.IsRightAdjoint :=
  sorry

example {C : Type u} [Category.{v} C] {D : Type u'} [Category.{v} D]
    (G : D ⥤ C) [G.IsRightAdjoint] : SolutionSetCondition.{v} G :=
  sorry
```

Mathlib は、$G$ に左随伴結合があるというステートメントに対して `G.IsRightAdjoint` を書き込むことに注意してください。
:::

::: lean exr:aft-lean
:::

## それについて話してください

- 無料のグループは、削減された単語から、または @thm:aft-general によって構築できます。それぞれの構造から分かることと、他の構造から分からないことを友人に説明してください。
- 順序数と完全なブール代数は、さまざまな理由で解集合条件を満たしません。 2 つの理由を自分の言葉で説明してください。
- @thm:aft-freyd-preorder は、完全性と小ささが混在しないと言っています。随伴関手定理では、オブジェクトが適切なクラスを形成する圏内のオブジェクトのセットが必要である理由を説明します。
- 一般定理は生成されるオブジェクトのサイズを制限し、特殊定理はサブオブジェクトを制限し、共分離集合を求めます。群、ベクトル空間、コンパクト ハウスドルフ空間の場合、どの定理が適用しやすいでしょうか?
- 小規模プロジェクト: パッケージ `aft` を使用して、2 つの要素が生成する次数 $8$ の二面体群のサブグループをリストし、それぞれを生成するマップ $\{a, b\} \to D_4$ を数えます。
