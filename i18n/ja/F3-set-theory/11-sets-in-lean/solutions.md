---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:stl-types-sets
1. そのタイプは `Set ℕ` で、`6 ∈ {n | n % 3 = 0}` は定義上、ステートメント `6 % 3 = 0` です。
2. セット `A : Set α` はタイプ `α` 内に存在するため、その補数は `A` にない `α` の項のセットになります。 ZFC では、セットの周囲に固定された型はなく、セットの補数が適切なクラスになります。
3. いいえ。`evens : Set ℕ` のメンバーは自然数であり、`evens` は自然数ではないため、`evens ∈ evens` は型チェックを行いません。
:::

::: answer chk:stl-cardinal
1. `Type 3` で、@prop:stl-cardinal-quotient によって。
2. `#ℕ` は `Cardinal.{0}` にあり、`#(ULift.{1} ℕ)` は `Cardinal.{1}` にあり、Leanは 1 つのタイプの項のみを比較します。最初に左側を持ち上げる必要があります: `Cardinal.lift.{1} #ℕ = #(ULift.{1} ℕ)`。
3. 型の比較可能性、`Function.Embedding.total`、および基数の順序の全体。
:::

::: answer chk:stl-ordinal
1. 順序数 $5$: `Fin 5` の順序は、5 つのメンバーを持つ有限線形順序です。
2. その `α` は、`Type 0` のある型と同等です。
3. `Ordinal.univ.{0, 1}` は、`Type 2` に存在する `Ordinal.{1}` の用語です。 `Ordinal.{0}` は `Type 1` に住んでいます。
:::

::: answer chk:stl-choice
1. `Classical.choice` から派生した `h.some` を使用しており、Leanはその公理から値を計算できません。
2. `propext`、`Classical.choice`、`Quot.sound`。
3. いいえ。`decide` は決定手順を評価しますが、`#print axioms` はそのような証明の公理を示しません。
:::

::: answer chk:stl-zfset
1. たとえば、`PSet.mk Bool A` と `A false = ∅` および `A true = {∅}`、および `PSet.mk (Fin 3) B` と `B 0 = ∅`、`B 1 = {∅}`、および `B 2 = ∅` です。 2 番目のツリーは子 $\emptyset$ を繰り返し、両方とも $\{\emptyset, \{\emptyset\}\}$ を与えます。
2. 同じメンバーを持つ 2 つのプリセットは、たとえばインデックス タイプによってツリーとして異なる場合があります。 ZFC には拡張性が必要なので、`ZFSet` でそれらを識別します。
3. Foundation (@def:zfc-foundation): 空ではない各セットには、それから独立したメンバーが含まれています。
:::

::: answer chk:stl-milestone
1. `False`、`h : 2 ^ ℵ₀ = ℵ_ ω` を前提としています。
2. 補題 `cof_aleph_omega` は変更されます。 $\aleph_{\omega_1}$ の共終性は $\aleph_1$ であるため、証明では $\aleph_0 < \aleph_1$ が得られますが、これは矛盾しません。証明には他の情報が必要ですが、@cor:cof-continuum-not-aleph-omega はそれを提供しません。
3. 補題 `cof_omega` は、極限 $\alpha$ に対してのみ $\operatorname{cf} \omega_\alpha = \operatorname{cf} \alpha$ を示します。後継の$\alpha$は$\omega_\alpha$が正規です。
:::

::: answer chk:stl-comparison
1. `Type 1` に存在するタイプ `Ordinal.{0}`。
2. `3 : ℕ` と `π : ℝ` はセットではなく項であり、`∈` には、メンバーが左側の型を持つ右側のセットが必要です。 `ℝ` にはメンバーシップのインスタンスがありません。
3. `Cardinal.{0}` の基数は、`Cardinal.{1}` の基数と同様に、数えられず、規則的で、強力な制限です。
:::

## 演習

::: solution exr:stl-read
1. 同じタイプのすべてのセット $A$ および $B$、$A \cap B \subseteq A$。これは、交差の定義からわかる F1 の事実です。
2. $\mathbb{N}$ の冪集合には基本的な $2^{\aleph_0}$ があります。この証明では、$\#\mathcal{P}(\mathbb{N})$ を $2^{\#\mathbb{N}}$ に書き換え、次に $\#\mathbb{N}$ を $\aleph_0$ に書き換えます。これは部分的に@prop:crd-continuumです。
3. 各基数 $c$ は $2^c$ より小さい: カントールの定理。
:::

::: solution exr:stl-names
```lean
example (c : Cardinal) : c < 2 ^ c := cantor c
example (α β : Type) (f : α → β) (g : β → α)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    ∃ h : α → β, Function.Bijective h := Function.Embedding.schroeder_bernstein hf hg
example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ * κ = κ := mul_eq_self h
example : ¬ Small.{0} Ordinal.{0} := not_small_ordinal
```

これらは、カントールの定理、シュレーダー・バーンスタインの定理、@thm:crd-hessenberg、および @prop:stl-not-small の形式のブラリ・フォルティのパラドックスです。
:::

::: solution exr:stl-set-ops
```lean
def threes : Set ℕ := {n | n % 3 = 0}
def evens' : Set ℕ := {n | n % 2 = 0}
example : 6 ∈ evens' ∩ threes := ⟨rfl, rfl⟩
example : 4 ∉ evens' ∩ threes := fun h => absurd (show 4 % 3 = 0 from h.2) (by decide)
example : 3 ∈ evens' ∪ threes := Or.inr rfl
```

交差のメンバーは証明のペアであるため、`⟨rfl, rfl⟩` は `6 % 2 = 0` と `6 % 3 = 0` を証明します。 2 番目の場合、`h.2` は `4 % 3 = 0` を証明しますが、`decide` はこれを反論します。組合のメンバーは一方の側の証拠です。 `Or.inr`が右サイドを取る。
:::

::: solution exr:stl-card-bool
```lean
example : #Bool = 2 := by simp
example : #(Fin 2) = #Bool := mk_congr finTwoEquiv
```

`simp` は有限型の基数を知っています。 `finTwoEquiv` は `Fin 2` と `Bool` の等価であり、`mk_congr` は @prop:stl-cardinal-quotient によってそれを基数の等価に変換します。
:::

::: solution exr:stl-set-ext
```lean
example {α : Type} (A B C : Set α) : A ∩ (B ∪ C) = (A ∩ B) ∪ (A ∩ C) := by
  ext x
  simp only [Set.mem_inter_iff, Set.mem_union]
  tauto
example {α : Type} (A B : Set α) : (A ∪ B)ᶜ = Aᶜ ∩ Bᶜ := by
  ext x
  simp
```

`ext x` の次の目標は `x ∈ A ∩ (B ∪ C) ↔ x ∈ A ∩ B ∨ x ∈ A ∩ C` です。 `simp only` ステップはメンバーシップを「and」と「or」に変換し、`tauto` は残る論理の法則を証明します。 2 番目では、`simp` が両方の手順を実行します。
:::

::: solution exr:stl-set-diff
```lean
example {α : Type} (A B : Set α) : A \ B ⊆ A := fun _ hx => hx.1
example {α : Type} (A B : Set α) : (A \ B) ∩ B = ∅ := by
  ext x
  simp only [Set.mem_inter_iff, Set.mem_sdiff, Set.mem_empty_iff_false, iff_false]
  tauto
```

`x ∈ A \ B` の証明は、`x ∈ A` の証明と `x ∉ B` の証明のペアであるため、`hx.1` が最初になります。 2 番目では、`simp only` の後のゴールは `¬ ((x ∈ A ∧ x ∉ B) ∧ x ∈ B)` です。
:::

::: solution exr:stl-card-fin
```lean
example (n : ℕ) : #(Fin n) = n := by simp
example : #(Fin 3 × Fin 4) = 12 := by simp
```

`simp` は、`mk_fin` とルール $\#(\alpha \times \beta) = \#\alpha \cdot \#\beta$ を使用し、基数間で $3 \cdot 4 = 12$ を計算します。
:::

::: solution exr:stl-aleph0
```lean
example : ℵ₀ + ℵ₀ = ℵ₀ := aleph0_add_aleph0
example : ℵ₀ * ℵ₀ = ℵ₀ := aleph0_mul_aleph0
example : ℵ₀ * ℵ₀ = ℵ₀ := mul_eq_self le_rfl
```

3 番目の証明では、`mul_eq_self` は $\aleph_0 \le \aleph_0$ を必要とし、`le_rfl` はそれを与えます。
:::

::: solution exr:stl-card-set-nat
```lean
example : #(Set ℕ) = 2 ^ ℵ₀ := by rw [mk_set, mk_nat]
example : #ℕ < #(Set ℕ) := by rw [mk_set]; exact cantor _
```

`rw [mk_set]` の次の目標は、カントールの定理である $\#\mathbb{N} < 2^{\#\mathbb{N}}$ です。
:::

::: solution exr:stl-continuum-omega-omega
```lean
theorem cof_aleph_omega_add : (ℵ_ (ω + ω)).ord.cof = ℵ₀ := by
  rw [ord_aleph, cof_omega (isSuccLimit_add ω isSuccLimit_omega0),
    cof_add _ omega0_ne_zero, cof_omega0]
example : (2 : Cardinal) ^ ℵ₀ ≠ ℵ_ (ω + ω) := by
  intro h
  have key := lt_cof_ord_power (a := ℵ₀) (b := 2) le_rfl one_lt_two
  rw [h, cof_aleph_omega_add] at key
  exact lt_irrefl _ key
```

順序数 $\omega + \omega$ は `isSuccLimit_add` による制限であるため、$\operatorname{cf} \omega_{\omega + \omega} = \operatorname{cf}(\omega + \omega)$ になります。 `cof_add`、$\operatorname{cf}(\omega + \omega) = \operatorname{cf} \omega = \aleph_0$ による。残りは、$\omega$ の代わりに $\omega + \omega$ を使用したセクション 11.6 の証明です。
:::

::: solution exr:stl-omega-transitive
```lean
theorem mem_ofNat_mem_omega (n : ℕ) (z : ZFSet) (hz : z ∈ ZFSet.mk (PSet.ofNat n)) :
    z ∈ ZFSet.omega := by
  induction n generalizing z with
  | zero => exact absurd hz (ZFSet.notMem_empty z)
  | succ n ih =>
    have e : ZFSet.mk (PSet.ofNat (n + 1)) =
        insert (ZFSet.mk (PSet.ofNat n)) (ZFSet.mk (PSet.ofNat n)) := rfl
    rw [e, ZFSet.mem_insert_iff] at hz
    rcases hz with rfl | hz
    · exact ⟨⟨n⟩, PSet.Equiv.rfl⟩
    · exact ih z hz

example : ZFSet.omega.IsTransitive := by
  intro y hy z hz
  induction y using Quotient.inductionOn with
  | h x =>
    obtain ⟨⟨n⟩, h⟩ := hy
    rw [ZFSet.mk_eq, ZFSet.sound h] at hz
    exact mem_ofNat_mem_omega n z hz
```

紙の上では、$\omega$ のメンバーはセット $n$ であり、$n + 1 = n \cup \{n\}$ のメンバーは $n$ と $n$ のメンバーです。 $n$ での帰納により、$n$ の各メンバーは $\omega$ のメンバーになります。Leanでは、`PSet.ofNat 0` のセットはメンバーを持たない空のセットです。このステップでは、メンバーは、帰納法仮説によると、`ZFSet.omega` のインデックス `n` にある `PSet.ofNat n` のセット、またはそのメンバーです。定理の場合、`ZFSet.omega` のメンバー `y` は拡張的に `PSet.ofNat n` に等しいため、`y` のメンバー `z` はその集合のメンバーになります。
:::

::: solution exr:stl-not-small
```lean
example : ¬ Small.{0} Ordinal.{0} := not_small_ordinal
example : ¬ ∃ α : Type, Nonempty (Ordinal.{0} ≃ α) := by
  rintro ⟨α, ⟨e⟩⟩
  exact not_small_ordinal (Small.mk' e)
```

`Type 0` の型との等価性により、`Ordinal.{0}` は `Small.mk'` だけ小さくなり、`not_small_ordinal` と矛盾します。第 3 章では、順順序数が集合を形成するという矛盾がありました。ここでは、`Type 0` のすべての順序数の型が存在しますが、1 レベル上の同じ引数 (@prop:stl-not-small) である `Type 0` の型にすることはできません。
:::

::: solution exr:stl-pset-equal
```lean
example : ZFSet.mk (PSet.mk Bool (fun _ => ∅)) = {∅} := by
  apply ZFSet.ext
  intro z
  rw [ZFSet.mem_singleton]
  induction z using Quotient.inductionOn with
  | h x =>
    rw [ZFSet.mk_eq, ZFSet.mk_mem_iff]
    constructor
    · rintro ⟨b, h⟩
      exact ZFSet.sound h
    · intro h
      exact ⟨true, ZFSet.exact h⟩
```

拡張性により、`z = ∅` のときに集合 `z` が左側のメンバーであることを示すだけで十分です。 `z` はプリセット `x` のセットとして記述します。次に、`x` が拡張的にその 2 つの子のいずれかに等しく、両方の子が `∅` である場合、`x` はプリセットのメンバーになります。したがって、メンバーシップは、`x` は拡張的に `∅` に等しいと述べており、これはステートメント `ZFSet.mk x = ∅` です。 `ZFSet.sound` と `ZFSet.exact` は、2 つの形式の中間に位置します。
:::

::: solution exr:stl-axioms
```lean
theorem pow_example : (2 : Cardinal) ^ ℵ₀ ≠ ℵ₀ := (cantor ℵ₀).ne'
#print axioms pow_example
```

Mathlib に関する論文によると、このライブラリには依存的に型付けされた基礎があり、古典数学に重点が置かれています。 Lean のロジックは型理論であり、ライブラリはそれに基づいて 3 つの公理を使用します。 `pow_example` の場合、Leanは `propext`、`Classical.choice`、および `Quot.sound` をリストします。基数に関するほとんどの定理は、基数に関する順序が選択を使用しているため、3 つすべてを示しています。つまり、その全体性は `Function.Embedding.total` (セクション 11.2) から来ています。セクション 11.4 の `two_ne_three` のように、自然数に関して `decide` によって証明された定理は公理を使用しません。
:::

::: solution exr:stl-ch-formal
```lean
def CH : Prop := (2 : Cardinal.{0}) ^ ℵ₀ = ℵ_ 1
example : CH ↔ (2 : Cardinal.{0}) ^ ℵ₀ = ℵ_ 1 := Iff.rfl
```

Han と van Doorn は、Lean 内で、一次論理の公式と、そのような公式のセットとしての理論 ZFC を定義します。連続体仮説は、その言語の 1 つの公式です。彼らの定理は、それもその否定も ZFC からの正式な証明がないと言っており、Leanで強制法的に構築されたブール値モデルでこれを示しています。ここでのステ​​ートメント `CH` は、その言語の公式ではありません。これは、タイプ `Cardinal.{0}` に関するLeanのステートメントです。つまり、彼らの定理は形式理論 ZFC における証明可能性に関するものであり、それ自体ではLeanにおける `CH` を解決するものではありません。
:::
