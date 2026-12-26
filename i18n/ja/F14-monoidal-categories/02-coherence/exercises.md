---
title: 演習
---

::: exercise exr:mlch-words {level=1}
$\{a, b, c\}$ でこれら 3 つの単語の普通の単語と標準形を見つけます。
$$ ((a \otimes I) \otimes b) \otimes (I \otimes (c \otimes b)) , \qquad (a \otimes (I \otimes I)) \otimes a , \qquad I \otimes (I \otimes I) . $$
そのうちのどれの間に形式射が存在しますか?
:::

::: exercise exr:mlch-which-formal {level=1}
各部分は、モノイド範疇内の同じソースとターゲットを持つ 2 つの射を与えます。それらは 2 つの形式射影 $v \to w$ の値ですか?彼らは平等ですか？

1. $\lambda_{I \otimes A}$ および $1_I \otimes \lambda_A$、$I \otimes (I \otimes A)$ から $I \otimes A$。
2. 空間 $V = K^2$ のマップ $x \otimes y \mapsto y \otimes x$ と $V \otimes V$ のアイデンティティ。
3. $\alpha_{B, C, D} \circ ((f \otimes 1_C) \otimes 1_D)$ および $(f \otimes (1_C \otimes 1_D)) \circ \alpha_{A, C, D}$、射 $f \colon A \to B$ の場合。
4. $\alpha_{T, T, T}$ および $\alpha_{T, T, T} \circ \alpha_{T, T, T}$ ($(T \otimes T) \otimes T = T \otimes (T \otimes T)$ を持つオブジェクトの場合)。
:::

::: exercise exr:mlch-four {level=1}
4 つの要素 $a$、$b$、$c$、$d$ の 5 つの括弧と、それらの間の 5 つのステップを書きます。各単語の @prop:mlch-routes のメジャー $m$ を計算します。最初の単語から最後の単語までのルートは何通りあり、その長さはどれくらいですか?
:::

::: exercise exr:mlch-strict-pentagon {level=1}
1. $\mathcal{D}$ を厳密なモノイダル圏とする。五角形と三角形は何を示していますか?
2. $M$ を可換モノイドとする。これは、1 つのオブジェクト $\ast$ を持つ厳密なモノイド カテゴリを与えます。射は $M$ の要素であり、$\circ$ と $\otimes$ は両方とも $M$ の積です。次に、アソシエータを可逆要素 $a \in M$ に置き換え、$\lambda$ と $\rho$ を可逆要素 $l$ と $r$ に置き換えます。 $a$、$l$、$r$ のうち、モノイド カテゴリがまだあるのはどれですか?
:::

::: exercise exr:mlch-group-cayley {level=2}
$G$ をグループとし、要素をオブジェクトとして、恒等射のみを持つモノイダル圏として見ます。

1. $\mathcal{E}(G)$ のオブジェクトと射を説明します。
2. @thm:mlch-strictification は $G$ に対して何と言っていますか?
3. ケイリーの定理を推定します。$G$ は、集合 $G$ の順列のグループと同型です。逆数はどこで使用しますか?
:::

::: exercise exr:mlch-loops {level=2}
1. $f \colon v \to v$ を形式射とする。各モノイダル圏における $f(X)$ が $v(X)$ の恒等式であることを示します。
2. $K$ には 2 つ以上の要素があり、$c \in K$ には $c \neq 0, 1$ が含まれます。 $c$ の乗算は、$V$ では自然な同型 $V \otimes V \to V \otimes V$ です。 $V \neq 0$ の場合、形式射 $a \otimes a \to a \otimes a$ の値ではないことを示します。
3. スカラーなしの式で与えられる $K$ 空間の 2 つの異なる自然同型写像 $(V \otimes W) \otimes V \to V \otimes (W \otimes V)$ を求めます。どっちが正式なの？
:::

::: exercise exr:mlch-free-monoid {level=2}
$S^*$ を、文字の有限シーケンスの集合である $S$ 上の自由モノイドとします。私たちはそれを恒等射のみを持つモノイダル圏として見ます。

1. $v \mapsto \bar v$ が厳密なモノイド関手 $\mathcal{F}(S) \to S^*$ であり、等価であることを示します。
2. 関手 $r \colon S^* \to \mathcal{F}(S)$ は、$p$ を通常の形式に送信します。それを強いモノイドにする構造を見つけてください。厳しいですか？
3. パート 1 のステートメントが @thm:mlch-coherence を暗示していることを示します。
:::

::: exercise exr:mlch-invertible {level=2}
$G$ をグループ、$\omega$ を $K^\times$ の値を持つ $G$ の正規化された 3 共サイクルとします。

1. $A \otimes B \cong I \cong B \otimes A$ を持つオブジェクト $B$ が存在する場合、モノイド カテゴリのオブジェクト $A$ を可逆と呼びます。厳密な骨格モノイダル圏の可逆オブジェクトが $\otimes$ の下にグループを形成することを示します。
2. $\mathsf{Vect}_K(G, \omega)$ を厳密な骨格カテゴリとモノイド的に等価なものとします。 $\omega$ が共有境界であることを示します。
3. $\omega = 1$ にしましょう。一部の $a \in G$ について、段階空間 $V$ と $V \cong K_a$ のカテゴリとモノイド的に等価な、厳密な骨格モノイド カテゴリを見つけます。
:::

::: exercise exr:mlch-left-module {level=3}
$\mathcal{C}$ の左加群エンド関手には、自然同型 $\gamma_{X, Y} \colon X \otimes F(Y) \to F(X \otimes Y)$ があります。

1. $M$ をモノイドとします。 $f \colon M \to M$ と $f(xy) = x f(y)$ のすべてのマップとその構成を検索します。
2. $\mathcal{C}^{\mathrm{rev}}$ を製品 $A \otimes^{\mathrm{rev}} B = B \otimes A$ のカテゴリ $\mathcal{C}$ とします。 $\mathcal{C}$ のものから $\alpha$、$\lambda$、$\rho$ を探します。
3. $\gamma$ が満たさなければならない 2 つのルールを記述します。 $- \otimes A$ が左モジュールのエンド関手であることを示します。
4. 構成が等価な左加群エンド関手の圏はどのモノイダル圏と一致しますか?
:::

::: exercise exr:mlch-degree {level=2}
$n \ge 3$ 因子のすべての括弧のグラフを作成します。

1. 正確に $n - 2$ エッジが各点で交わることを示します。
2. $n = 5, 6, 7$ の点の数からエッジの数を推定します。
:::

::: exercise exr:mlch-count {level=2 compute=true}
`coherence` パッケージの `LeftBrackets`、`Graph`、`Count` を使用します。 $n = 3, 4, 5, 6, 7$ の場合、ブラケットの数とブラケット間のステップ数を見つけます。次に、左側のすべてのブラケットから右側のすべてのブラケットまでのルートを数え、最短ルートと最長ルートの長さを見つけます。 @prop:mlch-routes、@exr:mlch-degreeと比較してください。
:::

::: exercise exr:mlch-lean {level=2 lean=true}
Leanで @ex:mlch-one-line の方程式を 2 回証明します。1 回目は `monoidal` 戦術を使用し、もう 1 回は手作業で証明します。 Mathlib では、`f ▷ X` は $f \otimes 1_X$、`X ◁ f` は $1_X \otimes f$、そして `f ≫ g` は最初に `f`、次に `g` になります。

```lean
import Mathlib.Tactic.CategoryTheory.Monoidal.Basic
open CategoryTheory MonoidalCategory

example {V : Type*} [Category V] [MonoidalCategory V] (A B C : V) :
    (ρ_ A).hom ▷ B ▷ C ≫ (α_ A B C).hom =
      (α_ A (𝟙_ V) B).hom ▷ C ≫ (α_ A (𝟙_ V ⊗ B) C).hom ≫
        A ◁ (α_ (𝟙_ V) B C).hom ≫ A ◁ (λ_ (B ⊗ C)).hom := by
  sorry
```
:::

::: exercise exr:mlch-termination {level=3}
単語には単位を使用できます。ステップは、単語の $(x \otimes y) \otimes z$ の部分を $x \otimes (y \otimes z)$ に、または $I \otimes x$ の部分を $x$ に、または $x \otimes I$ の部分を $x$ に置き換えます。ここで、$x$、$y$、および $z$ は任意の単語です。

1. @prop:mlch-routes のメジャー $m$ を単位付きの単語に拡張し、ステップごとに低下することを示します。
2. どのステップからも開始されない単語が正規形であることを示します。
3. $v$ を単語としましょう。 $v$ からの各ステップ シーケンスは、ステップを実行する順序に関係なく、有限個のステップを経て $r(\bar v)$ で終了することを示します。
:::

::: exercise exr:mlch-composite-functor {level=3}
$F \colon \mathcal{C} \to \mathcal{D}$ および $F' \colon \mathcal{D} \to \mathcal{D}_1$ を強力なモノイド関手とし、$G_F$、$G_{F'}$、および $G_{F' \circ F}$ を @prop:mlch-strict-functor の証明の厳密な関手とします。 $G_{F' \circ F} = G_{F'} \circ G_F$ を表示します。
:::

::: exercise exr:mlch-direct {level=4 source=maclane1963natural}
五角形、三角形、および @thm:mnct-kelly からの単位を使用して、厳密なカテゴリを使用せずに、すべての単語の @thm:mlch-coherence を証明します。 @exr:mlch-terminationの手順と証明の形式を@sec:mlch-rewritingに書き換えて使用します。
:::

## それについて話してください

- *教えてください。* 「すべてのアソシエーターが通勤する図」と「すべての正式な図が通勤する」の違いを友達に説明してください。 1 つのオブジェクト $T$ と記号 $-1$ を使用します。
- いくつかの本には、「マクレーンの定理により、$\mathcal{C}$ は厳密であると仮定できる」と書かれています。この文が証明の正しい最初のステップであるモノイダル圏に関するステートメントとそうでないステートメントを見つけます。
- プロジェクト: @exr:mlch-termination の手順で、パッケージ `coherence` を単位付きの単語に拡張します。 $((I \otimes a) \otimes (b \otimes I)) \otimes c$ から到達できるすべての単語のグラフを描きます。
