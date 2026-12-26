---
title: サブタイプとバンドルされたデータ
---

構造には 1 つの値と、それに関する 1 つの証明を保持できます。このケースは非常に一般的であるため、Lean にはサブタイプという表記法があります。 Mathlib は、同じ考え方をより大きなスケールで使用します。線形マップは、関数とその関数が線形であることの証明を保持する構造です。

## サブタイプ

型 `α` と述語 `p : α → Prop` の場合、型 `{x : α // p x}` は値として `x : α` と `p x` の証明のペアを持ちます。

::: definition def:cls-subtype (サブタイプ)
**サブタイプ** `{x : α // p x}` は、`val : α` と `property : p val` の 2 つのフィールドを持つ構造 `Subtype p` です。値は `⟨a, h⟩` と書かれますが、`h : p a` となります。
:::

```lean
#check ({n : ℕ // n.Prime})
def F4.seven : {n : ℕ // n.Prime} := ⟨7, by norm_num⟩
#check F4.seven.val
#check F4.seven.property
#eval F4.seven.val
```

```text
{ n // Nat.Prime n } : Type
↑F4.seven : ℕ
F4.seven.property : Nat.Prime ↑F4.seven
7
```

Leanは、`F4.seven.val` を `↑F4.seven` として表示します。矢印は強制法です。自然数が必要な場合、Lean はサブタイプの値の周囲に `val` を配置し、上矢印がその場所をマークします (セクション 4.6)。サブタイプはサブセットではありません。サブセット `{n | n.Prime}` は、`Set ℕ` 型の項である `ℕ` の述語であり、その要素は自然数です。サブタイプは新しいタイプであり、その要素はペアです。 Mathlib は両方を使用し、必要に応じてセットを型に変換します。`S : Set α` の場合、型 `↥S` は `{x : α // x ∈ S}` です。

Mathlib の一部のタイプはサブタイプです。正の自然数は次の 1 つです。

```lean
#print PNat
```

```text
def PNat : Type :=
{ n // 0 < n }
```

サブタイプの関数は、その値を使用して証明を提供する必要があります。 2 つの偶数の合計は偶数であり、証明は結果に含まれます。

```lean
def F4.addEven (m n : {k : ℕ // Even k}) : {k : ℕ // Even k} :=
  ⟨m.val + n.val, m.property.add n.property⟩
#eval (F4.addEven ⟨4, by decide⟩ ⟨6, by decide⟩).val
```

```text
10
```

## バンドル型とアンバンドル型

A linear map from $V$ to $W$ is a function with two properties. Mathlib ではこれを 2 つの方法で表現できます。 In the unbundled form, the map is a function `f : V → W`, and a separate hypothesis `hf : IsLinearMap ℝ f` holds the two properties. In the bundled form, the map is one value of the structure `V →ₗ[ℝ] W`, which holds the function and the two proofs.

::: definition def:cls-bundled (Bundled and unbundled) {lean="none: a design of definitions, not a declaration"}
1 つの構造がデータとそのプロパティの証明を保持する場合、概念は **バンドル** され、データが単純な値であり、プロパティが別の仮説である場合にはバンドル化されません。
:::

```lean
#print LinearMap
```

```text
structure LinearMap.{u_14, u_15, u_16, u_17} {R : Type u_14} {S : Type u_15} [Semiring R] [Semiring S] (σ : R →+* S)
  (M : Type u_16) (M₂ : Type u_17) [AddCommMonoid M] [AddCommMonoid M₂] [Module R M] [Module S M₂] :
  Type (max u_16 u_17)
number of parameters: 11
parents:
  LinearMap.toAddHom : M →ₙ+ M₂
  LinearMap.toMulActionHom : M →ₑ[⇑σ] M₂
fields:
  AddHom.toFun : M → M₂
  AddHom.map_add' : ∀ (x y : M), self.toFun (x + y) = self.toFun x + self.toFun y
  MulActionHom.map_smul' : ∀ (m : R) (x : M), self.toFun (m • x) = σ m • self.toFun x
constructor:
  LinearMap.mk.{u_14, u_15, u_16, u_17} {R : Type u_14} {S : Type u_15} [Semiring R] [Semiring S] {σ : R →+* S}
    {M : Type u_16} {M₂ : Type u_17} [AddCommMonoid M] [AddCommMonoid M₂] [Module R M] [Module S M₂]
    (toAddHom : M →ₙ+ M₂) (map_smul' : ∀ (m : R) (x : M), toAddHom.toFun (m • x) = σ m • toAddHom.toFun x) : M →ₛₗ[σ] M₂
field notation resolution order:
  LinearMap, AddHom, MulActionHom
```

この構造は A1 が必要とするものよりも一般的です。 `M` のスカラーから `M₂` のスカラーまでのリング マップ `σ` があり、`V →ₗ[ℝ] W` は、`σ` が `ℝ` のアイデンティティである場合です。 The three fields are what A1 asks of a linear map: a function, and the two rules. @fig:cls-bundled は 2 つのフォームを並べて配置します。

::: figure fig:cls-bundled {fig=f4-cls-bundled width=0.95}
2 つの形式の線形マップ。 Unbundled, a function and a hypothesis about it are two separate values. Bundled, one value of `V →ₗ[ℝ] W` holds the function and the two proofs, and Lean coerces it to a function when you apply it.
:::

Mathlib は、線形マップ、リング マップ、連続マップ、およびそれらの間の同型写像など、頻繁に作成するマップをバンドルします。次に、`f.comp g` と `f + g` は、ライブラリ内で一度作成されたプルーフを使用して、再びバンドルされたマップになります。 `f : V →ₗ[ℝ] W` を取る補題には引数が 1 つ必要ですが、バンドルされていない形式では引数が 2 つ必要です。その代償として、新しい種類のマップごとに新しい構造が必要となり、補題がそれらの間を移動しなければならないということです。 `Continuous f` や `Injective f` など、作曲を目的としないプロパティはバンドルされていないままです。 @exr:cls-bundled は、線形マップの合計で 2 つの形式を比較します。

::: check chk:cls-subtypes
1. `F4.seven`のタイプと`F4.seven.val`のタイプは何ですか?
2. `{n : ℕ // n.Prime}` は `Set ℕ` の用語ですか? `{n : ℕ | n.Prime}`との違いは何ですか？
3. `F4.addEven` が `m.val + n.val` だけを返せないのはなぜですか?
:::
