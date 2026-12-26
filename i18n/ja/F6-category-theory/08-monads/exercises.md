---
title: 演習
---

::: exercise exr:mnd-maybe-laws {level=1}
$T$ をおそらくモナドとし、$X = \{a\}$ とします。セット $T(X)$、$T(T(X))$、$T(T(T(X)))$ とマップ $\eta_X$、$\mu_X$、$\eta_{T(X)}$、$T(\eta_X)$、$\mu_{T(X)}$、$T(\mu_X)$ をテーブルとして書き留めます。 @def:mnd-monadの3つの法則を確認してください。次に、マップ $\{a, b\} \to \{a\}$ で $\mu$ の自然性を確認します。
:::

::: exercise exr:mnd-maybe-algebras {level=1}
各点 $x_0 \in X$ が、おそらく $a(\ast) = x_0$ を持つモナドの代数 $(X, a)$ を与え、各代数がこのようにして正確に 1 つの点から生じることを示します。代数の射が点を保存する写像であることを示してください。
:::

::: exercise exr:mnd-ab-monad {level=1}
自由アーベル群関手 $S \mapsto \mathbb{Z}^{(S)}$ と忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ (@ex:adj-free-three) の間の付加のモナドを記述します。 $S = \{x, y\}$ の場合、$\mathbb{Z}^{(\mathbb{Z}^{(S)})}$ の要素 $2 e_u + 3 e_v$ ($u = e_x - e_y$ と $v = e_y$) で $\mu_S$ を計算します。
:::

::: exercise exr:mnd-two-point {level=1}
@prop:mnd-closure-operator を使用して、ポーズセット $\{0 < 1\}$ 上のすべてのモナドを検索します。そのうちの 1 つだけが恒等ではないことを示し、その代数を見つけてください。
:::

::: exercise exr:mnd-kleisli-partial {level=2}
$\mathsf{Set}_\ast$ を尖った集合のカテゴリとする。 @prop:mnd-maybe-partial を使用して、おそらくモナドの @thm:mnd-initial-terminal の比較関手 $L$ を関手 $\mathsf{Par} \to \mathsf{Set}_\ast$ として表示します。 $L$ が完全に忠実であり、[[本質的に全射関数|本質的に全射]]、つまり $\mathsf{Par}$ が $\mathsf{Set}_\ast$ と同等であることを示します。 $L$ は圏の同型ですか?
:::

::: exercise exr:mnd-power-set-algebras {level=2}
@prop:mnd-power-set-algebras の証明を終えます。 $X$ を $a(A) = \sup A$ との完全な格子とします。 $(X, a)$ が冪集合モナドの代数であることを示します。次に、そのような 2 つの代数間の写像がすべての最小上限を正確に保存する場合に代数の射であること、およびそのような写像が単調であることを示します。
:::

::: exercise exr:mnd-action-algebras {level=2}
$G$ をグループとします。モナド $G \times -$ の代数が $G$ の作用を持つ集合であり、代数の射が $f$ と $f(g x) = g f(x)$ の写像であることを示してください。 $G \times -$ が $\mathsf{Set}$ と $G$ セットの圏との間の付加のモナドであることを示します。 $\{0, 1, 2\}$ 上の $\mathbb{Z}/2 \times -$ の $4$ 代数を検索します。
:::

::: exercise exr:mnd-ab-monadic {level=2}
@thm:mnd-beck を使用して、忘却関手 $\mathsf{Ab} \to \mathsf{Set}$ がモナディックであることを示します。 @prop:mnd-grp-monadic の証明に従い、$C$ 上の積が可換であることを確認します。
:::

::: exercise exr:mnd-comonad-product {level=2}
セットの$A$を修正します。 $T(X) = X \times A$ と $\varepsilon_X(x, a) = x$ および $\delta_X(x, a) = ((x, a), a)$ が $\mathsf{Set}$ のコモナドであることを確認します。石炭とは、$\varepsilon_X \circ c = 1$ と $T(c) \circ c = \delta_X \circ c$ を含むマップ $c \colon X \to T(X)$ です。炭ジェブラが集合 $X$ と写像 $X \to A$ のペアであることを示します。コモナドが $T$ である付加語を見つけます。
:::

::: exercise exr:mnd-from-adjunction {level=3}
@thm:mnd-from-adjunction のコモナド半分を証明し、各ステップで使用される三角形恒等式または自然性平方に名前を付けます。次に、自由モノイド付加のコモナド $F G$ を計算します。モノイド $M$ に対して $F G(M)$、$\varepsilon_M$、および $\delta_M$ を記述し、単語 $(m_1)(m_2)$ で $\delta_M$ を評価します。
:::

::: exercise exr:mnd-list-monoids {level=3}
@thm:mnd-list-monoids の証明を終えます。 $M$ をモノイドとし、$a$ が $a([\,]) = e$ とそのエントリの積にリストを送信するようにします。一般結合法則を使用して、$(M, a)$ がリスト モナドの代数であることを証明します。代数からモノイドへ、そしてその逆の 2 つの構造が逆であることを示します。自由モノイド付加の比較関手は圏の同型であると推定します。
:::

::: exercise exr:mnd-initial-terminal {level=3}
@thm:mnd-initial-terminal のパート 2 を証明します。 $L$ が関手であること、$G \circ L = G_T$ と $L \circ F_T = F$ が関手であること、およびこれら 2 つのプロパティを持つ関手が他にないことを示します。次に、$L$ が完全に忠実であることを示します。つまり、$\mathcal{C}_T$ は、オブジェクト $F(X)$ の $\mathcal{D}$ の完全なサブカテゴリと同等です。
:::

::: exercise exr:mnd-beck {level=3}
@thm:mnd-beck の逆半分を証明してください。まずは$G = U^T$とします。 $f, g \colon (A, \alpha) \to (B, b)$ を代数の射とし、$s$ および $t$ を含む $e \colon B \to C$ を、$\mathcal{C}$ における $f$ および $g$ の分割等化器とします。 $c = e \circ b \circ T(s)$ は $(C, c)$ を代数にし、$e$ は代数の射であり、$\mathcal{C}^T$ の等化器であることを示します。 $U^T$ がこのイコライザーを作成することを示します。次に、等価性 $K$ を介して任意のモナド $G$ に渡します。
:::

::: exercise exr:mnd-chaus {level=3}
$X$をセットとします。 $A \subseteq X$ のセット $\widehat{A}$ の基礎を持つトポロジを $\beta X$ に与えます。 $\beta X$ がコンパクトなハウスドルフであることを示します。 $X$ からコンパクト ハウスドルフ空間 $K$ への各マップ $f$ が、正確に 1 つの連続マップ $\beta X \to K$、つまり $\mathcal{U} \mapsto \lim f(\mathcal{U})$ に拡張されていることを示します。 $X \mapsto \beta X$ が忘却関手 $\mathsf{CHaus} \to \mathsf{Set}$ に随伴したままであり、そのモナドが限外フィルター モナドであると推測します。このモナドを有限集合上で記述します。
:::

::: exercise exr:mnd-manes {level=4 source=manes1969}
@thm:mnd-manes の逆半分を証明してください。 $(X, a)$ を限外フィルター モナドの代数とする。 $A$ を含む各限外フィルター $\mathcal{U}$ に対して、$a(\mathcal{U}) \in A$ のときに閉じた $A \subseteq X$ を呼び出します。閉集合がトポロジを形成すること、$\mathcal{U}$ が $a(\mathcal{U}) = x$ のときに正確に $x$ に収束すること、およびこのトポロジがコンパクト ハウスドルフであることを示します。これが $a = \lim$ をもつ唯一のコンパクトなハウスドルフ トポロジーであり、代数の射が連続であることを示します。
:::

::: exercise exr:mnd-moggi {level=4 source=moggi1991}
$T$ を $\mathsf{Set}$ 上のモナドとします。 $t_{X, Y} \colon X \times T(Y) \to T(X \times Y)$ を $t(x, w) = T(y \mapsto (x, y))(w)$ で定義します。 $t$ が $X$ および $Y$ で自然であること、$t(x, \eta_Y(y)) = \eta_{X \times Y}(x, y)$、および $t$ が $\mu$ と互換性があることを示します。 $t$ が $X$ 内で自然であり、$X = \{\ast\}$ のこの式に一致する唯一のファミリーであることを示します。次に、$t$ を使用して、$m \colon X \to T(Y)$ および $f \colon X \times Y \to T(Z)$ のプログラム `do let y ← m x; f x y` に意味を与えます。
:::

::: exercise exr:mnd-compute {level=2 compute=true}
`monad` パッケージの関数 `Algebras` を冪集合モナドとともに使用して、$3$ 要素を含むセットの代数を数えます。 @prop:mnd-power-set-algebras で答えを説明してください。$\{0, 1, 2\}$ に完全な格子をリストしてください。次に、おそらくモナドの代数と $3$ 点上の $\mathbb{Z}/3 \times -$ の代数を数え、両方の答えを説明します。
:::

::: exercise exr:mnd-lean {level=2 lean=true}
Mathlib では、`Adjunction.toMonad` は @thm:mnd-from-adjunction のモナドです。その単位は `η` で、その乗算は `μ` です。 `rfl` を使用して、定義がテキストと一致していることを示します。

```lean
import Mathlib.CategoryTheory.Monad.Adjunction
open CategoryTheory

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (X : C) : adj.toMonad.obj X = G.obj (F.obj X) :=
  sorry

example {C D : Type*} [Category C] [Category D] {F : C ⥤ D} {G : D ⥤ C}
    (adj : F ⊣ G) (X : C) :
    adj.toMonad.μ.app X = G.map (adj.counit.app (F.obj X)) :=
  sorry
```
:::

::: lean exr:mnd-lean
:::

## それについて話してください

- モナドはモノイドのように見え、積として $\mu$、単位として $\eta$ を持ちます。モナドがどのような意味でモノイドであるのか、またどの圏に属するのかを友人に説明してください。
- Kleisli カテゴリは自由代数のみを保持し、Eilenberg-Moore カテゴリはそれらすべてを保持します。モノイドの場合、最初のオブジェクトと 2 番目のオブジェクトはどれですか?
- 群は $\mathsf{Set}$ に対してモナドであり、空間はそうではありませんが、コンパクト ハウスドルフ空間はモナドです。これが代数構造とトポロジーの違いについて何を物語っているか議論してください。
- Go プログラマーは、各ステップの後に `if err != nil { return err }` を書き込みます。 might モナド、またはエラーのモナドがこれらの行をどのように非表示にするかを説明してください。
- 小さなプロジェクト: パッケージ `monad` を使用して、乗算の下でモノイド $\{0, 1\}$ のモナド $M \times -$ を書き、`CheckLaws` で法則を確認し、$2$ および $3$ 点でその代数を数えます。
