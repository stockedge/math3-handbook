---
title: 演習
---

::: exercise exr:univ-nat-prop {level=1}
@def:univ-imax の法則に従って、`ℕ → Prop` と `ℕ → ℕ → Prop` の宇宙を見つけます。 Lean は `#check ℕ → Prop` 用にどれを印刷しますか?
:::

::: exercise exr:univ-poly-id {level=1}
`∀ α : Type, α → α` の世界を見つけてください。次に、`∀ α : Sort u, α → α` の宇宙をレベル式として求め、それを @prop:univ-imax-prop で簡略化します。
:::

::: exercise exr:univ-imax-1-0 {level=1}
$\mathrm{imax}\,1\,0$ と $\mathrm{imax}\,0\,1$ を計算します。それぞれについて、宇宙がそのレベルの `Sort` であるLeanの Π タイプを与えます。
:::

::: exercise exr:univ-constraint-fails {level=2}
各制約は@alg:univ-levelsで決定します。失敗したものごとに、失敗したときの評価を与えます。

1. $2 \le \max\,1\,(u + 1)$。
2. $\max\,u\,(v + 1) \le \mathrm{imax}\,u\,(v + 1)$。
3. $\mathrm{imax}\,u\,(\mathrm{imax}\,v\,w) \le \mathrm{imax}\,(\mathrm{imax}\,u\,v)\,w$。
:::

::: exercise exr:univ-ulift {level=2}
`ULift.{2} Bool`、`ULift.{0} (Type 1)`、`PLift (2 + 2 = 4)` のユニバースを与えます。 `Bool` と `ULift.{2} Bool` の間のマップを両方向に記述し、どのルールが各往復を `rfl` で保持するかを言います。
:::

::: exercise exr:univ-or-large {level=2}
第 8 章のように、`Ev : ℕ → Prop` にコンストラクター `zero : Ev 0` および `add_two : (n : ℕ) → Ev n → Ev (n + 2)` があるとします。@thm:univ-no-large-or の証明が `Ev 4` に当てはまらない理由を説明してください。Leanは `Ev.rec` に `Sort u` への動機を与えますか?
:::

::: exercise exr:univ-subsingleton-test {level=2}
各宣言に @def:univ-subsingleton-elim を適用し、その理由を示します。

1. `inductive Box : Prop | mk : (p : Prop) → Box`
2. `inductive Wrap (a : Prop) : Prop | mk : (h : a) → Wrap a`
3. `inductive Pt (α : Type) : α → Prop | mk : (x : α) → Pt α x`
4. `inductive Sq (α : Type) : α → Prop | mk : (x : α) → (y : α) → Sq α x`
:::

::: exercise exr:univ-pand {level=2}
`POr (a b : Prop) : Prop`を@prop:univ-prop-impredicativeの`PAnd`のスタイルで定義し、`POr a b ↔ a ∨ b`を証明します。 `POr a b` の証明を使用して、どちらの側が成り立つかを示す `Bool` を計算できますか?
:::

::: exercise exr:univ-compute-levels {level=2 compute=true}
宣言 `def Arr.{w, z} (α : Type w) (β : Type z) : Type (max w z) := α → β`、`def Fam.{w} : Type (w + 1) := Type w → Type w`、および `def Pred.{w} (α : Sort w) : Type := α → Prop` はそれぞれ、本体の宇宙が宣言された宇宙であることを要求します。各リクエストをレベルの方程式として記述し、それに対して `univ -leq l -than m` を両方向に実行します。Leanはどの宣言をどのレベルで拒否しますか?
:::

::: exercise exr:univ-compute-hurkens {level=2 compute=true}
`univ -hurkens 20000 -every 1000` を実行します。開始時と 1,000 番目のステップごとに項のサイズを報告します。レポートごとにサイズが増加していますか?出力は λC の項について何を示していますか?またその理由は何ですか?
:::

::: exercise exr:univ-lean-prop {level=2 lean=true}
Leanで `example : (∀ p : Prop, p → p) = (∀ p : Prop, p → p) := rfl` と `#check (∀ α : Type, α → α)` を確認します。最初のステートメントが `Prop` の項間の方程式である理由、および 2 番目のステートメントの型が `Type` にない理由を説明してください。
:::

::: lean exr:univ-lean-prop
:::

::: exercise exr:univ-lean-lift {level=2 lean=true}
Leanでは、`example (α : Type) : Type 1 := α` は失敗します。 `ULift`で修復し、`∀ (p : Prop) (h₁ h₂ : p), h₁ = h₂`を`proof_irrel`で1回、`rfl`で1回証明します。
:::

::: lean exr:univ-lean-lift
:::

::: exercise exr:univ-imax-prop-proof {level=3}
@prop:univ-imax-propを証明してください。次に、$\mathrm{imax}$ が結合的ではないことを示します。自然数 $a$、$b$、$c$ を $\mathrm{imax}\,a\,(\mathrm{imax}\,b\,c) \ne \mathrm{imax}\,(\mathrm{imax}\,a\,b)\,c$ で求めます。すべての $a$、$b$、および $c$ の $\mathrm{imax}\,a\,(\max\,b\,c) = \max\,(\mathrm{imax}\,a\,b)\,(\mathrm{imax}\,a\,c)$ も表示します。
:::

::: exercise exr:univ-level-decidable-proof {level=3}
@thm:univ-level-decidable を完全に証明してください。 $l$ の帰納法により、ケース $Z$ では、@alg:univ-levels のステップ 2 の形式が、ケースの各評価で $l$ の値を持つことを示します。次に、ステップ 3 が失敗した場合に $l \le m$ を否定する評価を与えます。
:::

::: exercise exr:univ-subsingleton-proof {level=3}
@thm:univ-subsingletonを証明してください。次に、`h : a = a` と `x : C a` について、トランスポート `h ▸ x` が定義上 `x` と等しいことを示し、証明で使用される 2 つのルールに名前を付けます。
:::

::: exercise exr:univ-hurkens-steps {level=3}
@thm:univ-hurkens を段階的に実行してください。 @eq:univ-sigma-tau の背後にある 4 つの β ステップを確認し、$\ell_1$ の各部分項の型を指定します。 λU⁻ のどのルールが $U$ タイプで、どのタイプが $\mathcal{P}\mathcal{P}U \to U$ ですか?
:::

::: exercise exr:univ-girard1972 {level=4 source=girard1972}
ジラールの 1972 年の論文は、彼のシステム U でブラリ・フォルティのパラドックスを形式化したもので、これには λU⁻ の種類、公理、規則と、もう 1 つの規則 $(\triangle, *)$ が含まれています。論文のパラドックスに関する部分を読んで、どの次数がそれ自体よりも小さいかを答えてください。なぜハルケンの用語に $(\triangle, *)$ ルールが必要ないのですか?
:::

::: exercise exr:univ-hurkens1995 {level=4 source=hurkens1995}
1995 年の Hurkens の論文は、1 つの方程式を満たすマップ $\sigma$ と $\tau$ を持つ宇宙 $U$ を構築し、$U$ の 1 つの点が十分に根拠があることを証明および反駁しています。この方程式を集合の表記で述べ、@eq:univ-hurkens-defsの項がβまで満たすことを示せ。
:::
