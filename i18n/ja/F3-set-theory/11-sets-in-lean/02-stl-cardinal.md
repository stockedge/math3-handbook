---
title: 型の商としての枢機卿
---

第 6 章では、集合の基数は初期順序数 (@def:crd-cardinal) です。 Mathlib は、カントール自身の考えに近い、別のルートをたどります。つまり、基数は等数型に共通するものです。型をクラスにグループ化し、型のクラスがその基数となります。 @fig:stl-cardinal-quotient は 3 つのクラスを示しています。

::: figure fig:stl-cardinal-quotient {fig=f3-stl-cardinal-quotient width=0.9}
型は等価性によってクラスにグループ化されます。 1 つの楕円内の型はそれらの間で等価性 (破線) を持っているため、同じ基数を持ちます。ここの楕円は、$2$、$\aleph_0$、および $2^{\aleph_0}$ のクラスです。
:::

## 宇宙

型自体は用語なので、型もあります。 Lean には、このための一連のユニバースがあります。

::: definition def:stl-universe-level (宇宙レベル)
Leanには、**ユニバース レベル** `u` ごとにユニバース `Type u` があり、レベルは $0, 1, 2, \dots$ とそれらを表す変数です。各ユニバースは次のユニバースのタイプです: `Type u : Type (u + 1)`。 `Type u` のすべての型を数値化した型が `Type (u + 1)` に存在します。
:::

宇宙 `Type 0` (`Type` とも書かれます) は、`ℕ`、`ℝ`、`Set ℕ` などの日常数学のタイプを保持します。 `Type u` がそれ自体のメンバーではないというルールは、すべてのセットのクラスがセットではないという ZFC のルールの一部を果たします。 @fig:stl-universes は、最初の 3 つのユニバースを示します。

::: figure fig:stl-universes {fig=f3-stl-universes width=0.85}
ユニバース `Type 0`、`Type 1`、および `Type 2`。色のタイプ、`Ordinal.{0}`、`Cardinal.{0}`、および `ZFSet.{0}` は、`Type 0` のすべてのタイプから構築されているため、`Type 1` に存在します。
:::

```lean
universe u v
open Cardinal

example : Type (u + 1) := Type u
example : Type (u + 1) := Cardinal.{u}
example (α : Type u) : Cardinal.{u} := #α
```

## あるタイプの枢機卿

`α` 型の基数は `Cardinal.mk α` で、`#α` と書きます。

::: proposition prop:stl-cardinal-quotient (商としてのカージナルス)
`Type u` の `α` 型と `β` 型については、「`α ≃ β` が同値である」という関係が同値関係となり、`Cardinal.{u}` はそれによる `Type u` の商となります。したがって、`α` から `β` への全単射がある場合に限り、$\#\alpha = \#\beta$ になります。タイプ `Cardinal.{u}` は `Type (u + 1)` に存在します。
:::

::: proof
同値 `α ≃ β` は、その逆関数が与えられた全単射です。同一性は等価性であり、等価性の逆元は 1 であり、2 つの等価性が構成されます。したがって、関係は帰納的、対称的、推移的です。 Mathlib は、この関係により `Cardinal.{u}` を `Type u` の商として定義し、`#α` を `α` のクラスとして定義します。 2 つのクラスは、それらの型が関連している場合、正確に等しい、これが主張です。商は `Type u` のすべてのタイプから構築されるため、`Type (u + 1)` に存在します。
:::

::: lean prop:stl-cardinal-quotient
:::

```lean
example (α β : Type) (e : α ≃ β) : #α = #β := mk_congr e
example (α β : Type) : #α = #β ↔ Nonempty (α ≃ β) := Cardinal.eq
example (n : ℕ) : #(Fin n) = n := mk_fin n
example : #ℕ = ℵ₀ := mk_nat
```

2 番目の例は @prop:stl-cardinal-quotient です。ステートメント `Nonempty (α ≃ β)` は、名前を付けずに等価性が存在することを示しています。タイプ `Fin n` には $n$ メンバー $0, \dots, n - 1$ があるため、その基数は基数として見られる自然数 $n$ になります。

## リフティング

`Cardinal.{0}` の基数と `Cardinal.{1}` の基数はタイプが異なるため、Lean はそれらを直接比較できません。マップ `Cardinal.lift` は、枢機卿をより高い宇宙に移動させます。それは、高位宇宙の `α` のコピーである `ULift α` の枢機卿に `#α` を送信します。

```lean
example (α : Type u) : Cardinal.lift.{v} #α = #(ULift.{v} α) := (mk_uLift α).symm
example (α : Type u) (β : Type v) :
    Cardinal.lift.{v} #α = Cardinal.lift.{u} #β ↔ Nonempty (α ≃ β) := lift_mk_eq'
example : Cardinal.lift.{1} ℵ₀ = ℵ₀ := lift_aleph0
```

2 番目の例では、2 つのユニバースの型を比較します。両方の基数を共通のユニバースに引き上げます。 3 番目は、$\aleph_0$ は各ユニバースで同じであると述べています。

## 枢機卿の比較

```lean
example (α β : Type) (f : α → β) (g : β → α)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    ∃ h : α → β, Function.Bijective h :=
  Function.Embedding.schroeder_bernstein hf hg
example (α β : Type) : Nonempty (α ↪ β) ∨ Nonempty (β ↪ α) := Function.Embedding.total α β
example (a b : Cardinal) : a ≤ b ∨ b ≤ a := le_total a b
```

`α` から `β` への注入がある場合、Mathlib は $\#\alpha \le \#\beta$ によって基数を順序付けします。最初の例はシュレーダー・バーンシュタインの定理であるため、この順序は反対称です。 2 番目はセットの比較可能性であり、選択が必要です (@thm:cho-equivalence)。これにより、3 番目の例が示すように、枢機卿に対する命令は完全になります。

::: check chk:stl-cardinal
1. `Cardinal.{2}` はどの宇宙に住んでいますか?
2. なぜLeanは双方をそのままの状態で`#ℕ = #(ULift.{1} ℕ)`と記載できないのでしょうか？
3. このセクションのどの定理で選択が使用されていますか?
:::
