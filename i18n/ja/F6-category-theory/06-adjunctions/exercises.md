---
title: 演習
---

::: exercise exr:adj-free-abelian-counit {level=1}
$F \colon \mathsf{Set} \to \mathsf{Ab}$ が $S$ を $\mathbb{Z}^{(S)}$ に送信し、忘れっぽい関手 $U$ に左隣接させます。 $S = \{a, b\}$でユニットを説明します。 $A = \mathbb{Z}/3$ については、係数 $\varepsilon_A \colon \mathbb{Z}^{(U(A))} \to A$ を記述し、それを $2 e_1 + e_2$ で計算し、オンであるが 1 対 1 ではないことを示します。
:::

::: exercise exr:adj-coproduct-count {level=1}
$X$、$Y$、$Z$ を $2$、$1$、$3$ 要素で設定します。マップ $X \sqcup Y \to Z$ とマップのペア $X \to Z$ と $Y \to Z$ をカウントします。マップ $Z \to X \times Y$ とマップのペア $Z \to X$ と $Z \to Y$ をカウントします。 @sec:adj-gallery の 2 つの等価性を説明する付属語はどれですか?
:::

::: exercise exr:adj-floor {level=1}
$\mathbb{Z}$ と $\mathbb{R}$ の間のガロア接続 $i \dashv \lfloor - \rfloor$ を使用して、$n \in \mathbb{Z}$ の $\lfloor r + n \rfloor = \lfloor r \rfloor + n$ と、各整数 $m \ge 1$ の $\lfloor \lfloor r \rfloor / m \rfloor = \lfloor r/m \rfloor$ を証明します。ヒント: 整数 $k$ が最大でも右側であるとき、正確には最大でも左側であることを示します。
:::

::: exercise exr:adj-dihedral {level=1}
$D_4$ を次数 $8$ の二面体群とし、回転 $r$ 次数 $4$ と反射 $s$ を持ちます。 $D_4^{\mathrm{ab}}$ を計算し、@prop:adj-abelianization を使用して、$D_4$ から乗法群 $\mathbb{C}^{\times}$ までの準同型写像をカウントします。
:::

::: exercise exr:adj-group-ring {level=2}
$G$ をグループ、$R$ をリングとします。環準同型 $h \colon \mathbb{Z}[G] \to R$ が $G$ から $R^{\times}$ までの群準同型 $g \mapsto h(e_g)$ に限定され、各群準同型 $G \to R^{\times}$ がちょうど 1 つの $h$ から生じることを示します。この全単射が自然であること、つまり $\mathbb{Z}[-] \dashv (-)^{\times}$ であることを示します。単位と個数を説明します。
:::

::: exercise exr:adj-pi0 {level=2}
$X$ をローカルにパス接続された空間とし、$\pi_0(X)$ をそのパス コンポーネントのセットとする。

1. $X$ の各パス コンポーネントが開いていること、および $X$ から離散空間へのマップが各パス コンポーネント上で一定である場合に正確に連続であることを示します。
2. $\mathsf{Top}(X, D(S)) \cong \mathsf{Set}(\pi_0(X), S)$ は、当然 $X$ および $S$ にあると推定され、ローカルでパスに接続されたスペース上で $\pi_0$ が $D$ に隣接したままになります。
3. これが $X = \mathbb{Q}$ に対して失敗することを示します。そのパス コンポーネントは点ですが、すべてのマップ $\mathbb{Q} \to \{0, 1\}$ が連続しているわけではありません。
:::

::: exercise exr:adj-fractions {level=2}
$\mathsf{Dom}_1$ を 1 対 1 の環準同型を持つ整数領域の圏とし、$\mathsf{Field}$ を体の圏、$\mathsf{Dom}_1$ の完全なサブ圏とします。 A4、@thm:idom-universal を使用して、[[分数のフィールド|分数のフィールド]] が包含に隣接したままであることを、単位 $a \mapsto a/1$ で示します。 $\mathsf{Field}$ は $\mathsf{Dom}_1$ に反映されますか? $\operatorname{Frac}$ を射 $\mathbb{Z} \to \mathbb{Z}[i]$ で記述します。
:::

::: exercise exr:adj-ring-forgetful {level=2}
忘却関手 $\mathsf{Ring} \to \mathsf{Set}$ には右随伴体がなく、忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ には右随伴体がないことを示します。インクルージョン $\mathsf{Ab} \to \mathsf{Grp}$ が積とイコライザーを保存することを 2 つの方法 (@thm:adj-preserves-limits による方法と直接計算による方法) で示します。
:::

::: exercise exr:adj-mono {level=2}
$F \dashv G$を$G \colon \mathcal{D} \to \mathcal{C}$にしましょう。 $G$ が単型性を単型性へ送信することを @eq:adj-natural から直接示します。 $\mathsf{Grp}$ の各単型性は 1 対 1 写像であると推測します。単型性を維持しない左随伴関数の例を示します。
:::

::: exercise exr:adj-two-origins {level=2}
G1、@prop:spq-two-origins の 2 つの原点を持つラインのハウスドルフ反射 (@prop:adj-hausdorff) を計算します。有限トポロジを使用して $\mathbb{R}$ のハウスドルフ反射を計算します。
:::

::: exercise exr:adj-representable {level=3}
$G \colon \mathcal{D} \to \mathcal{C}$ を局所的な小さなカテゴリ間の関手とする。 $\mathcal{C}$ の各オブジェクト $X$ について、関手 $\mathcal{C}(X, G(-)) \colon \mathcal{D} \to \mathsf{Set}$ が表現可能な場合に、$G$ が左共結合を持つことを示します。この関手のユニバーサル要素 (@def:yon-universal-element) が $X$ から $G$ へのユニバーサル矢印であることを示します。
:::

::: exercise exr:adj-polarity {level=3}
$R \subseteq X \times Y$ をリレーションとします。 $A \subseteq X$ および $B \subseteq Y$ の場合は次のように入力します。
$$ A' = \{ y : (a, y) \in R \text{ for all } a \in A \} , \qquad B' = \{ x : (x, b) \in R \text{ for all } b \in B \} . $$

1. $B \subseteq A'$ のときに $A \subseteq B'$ であることを正確に示して、2 つのマップが $\mathcal{P}(X)$ と $\mathcal{P}(Y)^{\mathrm{op}}$ の間のガロア接続を形成するようにします。
2. 閉集合 $A = A''$ が完全な格子を形成し、それが閉集合 $B = B''$ の格子に対して反同型であることを示します。
3. $x$ が $y$ を割るときの $X = Y = \{1, 2, 3, 4, 6, 12\}$ と $(x, y) \in R$ を取得します。 $A = \{2, 3\}$ と $A = \{4\}$ の $A'$ と $A''$ を計算し、すべての閉集合を記述します。
:::

::: exercise exr:adj-faithful {level=3}
$F \dashv G$ を $\varepsilon$ という単位にします。各 $\varepsilon_Y$ が準同型である場合、$G$ が正確に忠実であることを示します。 $F$ と単位の二重ステートメントを記述します。セットとスペースの間の付加文 $D \dashv U$ のステートメントを確認してください。
:::

::: exercise exr:adj-reflective-limits {level=3}
$\mathcal{A}$ を $\mathcal{C}$ の反射サブカテゴリとし、反射 $R$ と包含 $I$ を持ちます。

1. $D$ を、$I \circ D$ が $\mathcal{C}$ の制限 $(L, p)$ を持つような $\mathcal{A}$ の図とする。 $\eta_L$ は同型であるため、$L$ は $\mathcal{A}$ のオブジェクトと同型であり、$\mathcal{A}$ には $D$ の制限があることを示します。
2. $I \circ D$ のコリミット $S$ が $\mathcal{C}$ にある場合、$R(S)$ は $\mathcal{A}$ の $D$ のコリミットであることを示します。
3. $\mathsf{CHaus}$ は完全かつ共完全であると推測します。 2 つのコンパクトなハウスドルフ空間の余積と、数え切れないほど多くの 1 点空間の余積を説明します。
:::

::: exercise exr:adj-kan {level=4 source=kan1958}
Kan の論文では、主な例としてアーベル群のテンソル積と Hom が使用されました。アーベル群 $A$、$B$、$C$ の場合、$\operatorname{Hom}(B, C)$ を準同型群 $B \to C$ とします。

1. $\operatorname{Hom}(A \otimes B, C) \cong \operatorname{Hom}(A, \operatorname{Hom}(B, C))$ を $A$ と $C$ に表示し、$\mathsf{Ab}$ に $- \otimes B \dashv \operatorname{Hom}(B, -)$ を表示します。
2. $- \otimes B$ は直和とコーカーネルを保存し、$\operatorname{Hom}(B, -)$ は積とカーネルを保存すると推測します。
3. パート 2 と $\mathbb{Z}$ での $m$ による乗算のコーカーネルを使用して、$\mathbb{Z}/m \otimes \mathbb{Z}/n$ を計算します。
:::

::: exercise exr:adj-lawvere {level=4 source=lawvere1969}
ローヴェレは論理の量化子を随伴体として読みました。 $p \colon X \times Y \to Y$ を投影とし、$p^\ast \colon \mathcal{P}(Y) \to \mathcal{P}(X \times Y)$ を反転イメージとします。

1. $\exists_p \dashv p^\ast \dashv \forall_p$、$\exists_p(A) = \{ y : (x, y) \in A \text{ for some } x \}$ と $\forall_p(A) = \{ y : (x, y) \in A \text{ for all } x \}$ を表示します。
2. $\exists_p$ は和集合を保持し、$\forall_p$ は交差を保持すると推測します。 $\forall_p$ が共用体を保持しない $X = Y = \{0, 1\}$ の例を示します。
3. $g \colon Y' \to Y$ をマップ、$p' \colon X \times Y' \to Y'$ を投影とします。 $g^\ast \circ \exists_p = \exists_{p'} \circ (1_X \times g)^\ast$ を表示します。論理的には、これは、置換が量化子と交換できることを示しています。
:::

::: exercise exr:adj-galois-compute {level=2 compute=true}
$f \colon \{0, 1, 2, 3\} \to \{0, 1, 2\}$ をテーブル $(0, 0, 1, 2)$ を持つマップとする。

1. テスト `TestImages` と同様に、`subsets(4)` と `subsets(3)` を使用してサブセットのポーズセットを構築し、ビット マスク上の反転イメージ $f^\ast$ のテーブルを構築します。 $f_\ast(\{0, 3\})$ と $\forall_f(\{0, 1, 2\})$ を手動で見つけて、`LeftAdjoint` と `RightAdjoint` と比較します。
2. `Closure` を使用して $\{0, 1, 2, 3\}$ の閉じたサブセットをリストし、テスト `TestFixedPoints` のように 2 つのマップを交換した `Closure` を使用して、$\{0, 1, 2\}$ のクローズ サブセットをリストします。両方のリストの長さが同じであることを確認してください。
3. $G$ を、$\{0, 1, 2\}$ のサブセットからフルセット $\{0, 1, 2, 3\}$ への定数マップとする。 `LeftAdjoint` が下位随伴を見つけるかどうか、およびそれが何であるかを予測します。プログラムで確認してください。
:::

::: exercise exr:adj-lean-triangle {level=2 lean=true}
Mathlib では、付加 `adj : F ⊣ G` はフィールド `unit` および `counit` を持つ構造体であり、フィールド `right_triangle_components` は各オブジェクトの 2 番目の三角形恒等式を示します。ホム集合の全単射は `adj.homEquiv X Y` であり、`Adjunction.homEquiv_unit` は @eq:adj-transpose となります。 2 番目の三角形の恒等性を証明し、その後、係数 $\varepsilon_Y$ の転置が $G(Y)$ の恒等性であることを証明します。

```lean
import Mathlib.CategoryTheory.Adjunction.Basic
open CategoryTheory

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (Y : D) :
    adj.unit.app (G.obj Y) ≫ G.map (adj.counit.app Y) = 𝟙 (G.obj Y) :=
  sorry

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (Y : D) :
    adj.homEquiv (G.obj Y) Y (adj.counit.app Y) = 𝟙 (G.obj Y) := by
  sorry
```

Mathlib は矢印の順序で合成を書くことに注意してください: `f ≫ g` は $g \circ f$ です。
:::

::: lean exr:adj-lean-triangle
:::

## それについて話してください

- 前巻では、自由群、自由アーベル群、自由加群、多項式環の 4 つの構造でした。 @def:adj-adjunction が 4 つすべてについて一度に何を言っているのか、そしてなぜ自然性が定義の一部であるのかを友人に説明してください。
- 付属は、ホームセット、ユニットとカユニット、またはユニバーサルアローによって与えることができます。 @sec:adj-gallery の例で確認するのが最も簡単な定義はどれですか?また、証明で使用するのが最も簡単なのはどれですか?
- 右随伴は制限を維持します。代数の忘却関手は随伴体を残すのに、体から集合への忘却関手は随伴体を残さない理由を議論します。
- ガロア結合は、トポロジー、代数、順序理論、論理に現れます。あなたが知っている主題の中でもう 1 つ見つけて、その閉じた要素を説明してください。
- 小さなプロジェクト: `galois` パッケージを使用して、チェーン $0 < 1 < 2$ とガロア接続を形成する $\{0, 1\}$ のサブセットのポセットの間の単調マップのすべてのペアを見つけ、それらを数えます。
