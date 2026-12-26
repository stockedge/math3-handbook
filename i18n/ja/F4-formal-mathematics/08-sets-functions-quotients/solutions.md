---
title: ソリューション
---

## 小切手の答え

::: answer chk:sfq-sets
1. タイプは`Set ℕ`です。定義上、`3 ∈ {x : ℕ | x < 5}` はステートメント `3 < 5` です。
2. 各セットは 1 つの型で存在し、そのすべての要素はその型の項です。 `1 : ℕ` と `{1} : Set ℕ` という用語には異なるタイプがあるため、両方を保持するタイプはありません。
3. 新しい変数 `x : α` の目標 `x ∈ s ↔ x ∈ t`。
:::

::: answer chk:sfq-images
1. `y` と `y ∈ f '' s` の証明を導入し、その証明を `x` と `hx : x ∈ s` に分解し、`y` を `f x` に置き換えます。目標は`f x ∈ t`になります。
2. 両側は述語 `fun x => f x ∈ t₁ ∧ f x ∈ t₂` に展開されるため、計算後は同じ項になります。画像の法則の両側は、`∃ a, (a ∈ s₁ ∨ a ∈ s₂) ∧ f a = y` および `(∃ a ∈ s₁, f a = y) ∨ (∃ a ∈ s₂, f a = y)` の形式になります。これらは同等ですが異なる用語であり、同等であるには証明が必要です。
3. セクション 8.2 のように、定数マップ `fun _ : ℕ => 0` と `{0}` および `{1}`。もう 1 つは、F1 の @ex:fun-image-intersection のように、`ℝ` を `{-1}` および `{1}` と争うことです。
:::

::: answer chk:sfq-functions
1. `2 = 5`。 `ℕ` ではこれが false であるため、`f 2 = f 5` の関数は単射関数ではありません。
2. `F4.ofBij` は、実行するコードがない `Classical.choose` からその逆を取得します。 `F4.shift` は、その逆数を式 `x - 1` として与えます。
3. $2a = 2b$ は $a = b$ を与えるため、これは単射的です。これは全射的ではありません。$2n$ は偶数であるため、値 $1$ には入力がありません。
:::

::: answer chk:sfq-finite
1. `2` と出力されます。 `3` を 2 回目に挿入しても何も変わらないため、フィンセット `{3, 1, 3}` は `{1, 3}` になります。
2. 合計は、要素のリストによる `+` の折り畳みです。 `+` は結合的で可換であるため、リストの各順序は同じ結果を返し、その合計はリストに依存しません。セクション 8.6 では、これをリストからマルチセットへのリフトとして示しています。
3. `Finset ℕ` はデータの種類です。 `Fintype ℕ` はクラスであり、データのタイプでもあり、`ℕ` が無限であるため項はありません。 `Set.Finite s` は命題です。
:::

::: answer chk:sfq-subtypes
1. `x.val : ℝ` は番号で、`x.2 : x.val ∈ s` は `s` にあることの証明です。
2. `F4.sq` の値はサブタイプの項であるため、数値と、その数値が非負であることの証明のペアになります。 `ℝ` の関数は証明なしで実数を返します。
3. 2番目。 $(-1)^2 = 1^2$ なので、1 つ目は false です。
:::

::: answer chk:sfq-quotients
1. `Quotient.sound` は `a ≈ b` から `⟦a⟧ = ⟦b⟧` を与えます。 `Quotient.exact` は逆に、`⟦a⟧ = ⟦b⟧` から `a ≈ b` を与えます。
2. リフトには `a % 5 = b % 5 → a = b` の証明が必要ですが、$a = 0$ と $b = 5$ ではこれは誤りです。マップ `fun a => a % 5` がリフトされ、`a % 5` は `(a % 5) % 5 = a % 5` 以来、`a` のクラスに属します。
3. いいえ。`⟨1, 2, _⟩` と `⟨2, 4, _⟩` のペアは関連しており、分母が異なります。
:::

::: answer chk:sfq-extensionality
1. 加算は 2 番目の引数で帰納的に行われます。したがって、`x + 0` は `x` まで計算され、2 つの項は同じになります。 `0 + x` では、2 番目の引数は変数 `x` であり、計算は停止します。
2. `funext` が証明されるので、`Quot.sound`。
3. 同じメンバーを持つ 2 つのセットには、`x` から `↔` までの各 `x` で一致する述語があります。 `propext` は各 `↔` を `=` に変換し、その後 `funext` は述語の方程式を与えます。
:::

## ソリューション

::: solution exr:sfq-membership
最初のステートメントは `6 % 3 = 0` で、これは `rfl` によって成り立ちます。 2 つ目は、`7 % 2 = 0` の否定です。 3 番目の仮説 `x < 3` は `x < 5` を与えます。

```lean
example : (6 : ℕ) ∈ {x : ℕ | x % 3 = 0} := rfl
example : (6 : ℕ) ∈ {x : ℕ | x % 3 = 0} := by decide
example : (7 : ℕ) ∉ {x : ℕ | x % 2 = 0} := fun h => absurd h (by decide)
example : (7 : ℕ) ∉ {x : ℕ | x % 2 = 0} := by decide
example : {x : ℕ | x < 3} ⊆ {x : ℕ | x < 5} := by
  intro x hx
  have hx' : x < 3 := hx
  show x < 5
  omega
example : {x : ℕ | x < 3} ⊆ {x : ℕ | x < 5} := by
  intro x hx
  simp only [Set.mem_ofPred_eq] at hx ⊢
  omega
```

`decide` は、`ℕ` 全体を定量化するため、3 番目のステートメントでは機能しません。
:::

::: solution exr:sfq-set-identities
```lean
example (α : Type) (s t : Set α) : s ∩ (s ∪ t) = s := by
  ext x
  constructor
  · rintro ⟨hs, _⟩
    exact hs
  · intro hs
    exact ⟨hs, Or.inl hs⟩

example (α : Type) (s t : Set α) : (s ∩ t)ᶜ = sᶜ ∪ tᶜ := by
  ext x
  simp only [Set.mem_compl_iff, Set.mem_inter_iff, Set.mem_union]
  tauto

example (α : Type) (s t : Set α) : s \ t = s ∩ tᶜ := rfl
```

最後の同一性は定義により保持されます。つまり、両側が `{x | x ∈ s ∧ x ∉ t}` です。 2 番目の ID には除外された中間が必要で、`tauto` はそれを使用します。
:::

::: solution exr:sfq-finset-eval
```lean
#eval ({5, 1, 5, 2} : Finset ℕ)
#eval ({5, 1, 5, 2} : Finset ℕ).card
#eval (Finset.range 6).filter (fun n => n % 2 = 1)
#eval ∑ i ∈ Finset.range 4, i ^ 2
#eval (Finset.univ : Finset (Fin 3))
```

```text
{1, 5, 2}
3
{1, 3, 5}
14
{0, 1, 2}
```

finset が出力する順序は内部リストの順序であり、意味はありません。合計は$0 + 1 + 4 + 9 = 14$です。
:::

::: solution exr:sfq-image-laws
```lean
example (α β : Type) (f : α → β) (s₁ s₂ : Set α) :
    f '' (s₁ ∩ s₂) ⊆ f '' s₁ ∩ f '' s₂ := by
  rintro y ⟨x, ⟨h1, h2⟩, rfl⟩
  exact ⟨⟨x, h1, rfl⟩, ⟨x, h2, rfl⟩⟩

example (α β : Type) (f : α → β) (s : Set α) (t : Set β) :
    f '' s ⊆ t ↔ s ⊆ f ⁻¹' t := by
  constructor
  · intro h x hx
    exact h ⟨x, hx, rfl⟩
  · rintro h y ⟨x, hx, rfl⟩
    exact h hx

example (α β : Type) (f : α → β) (s : Set α) (t : Set β) :
    f '' s ⊆ t ↔ s ⊆ f ⁻¹' t := Set.image_subset_iff
```

`Set.image_subset_iff` という名前は、左側を読みます。セットのイメージはサブセットです。
:::

::: solution exr:sfq-interval-images
```lean
example : (fun x : ℝ => x + 1) '' Set.Icc 0 1 = Set.Icc 1 2 := by
  ext y
  simp only [Set.mem_image, Set.mem_Icc]
  constructor
  · rintro ⟨x, ⟨h0, h1⟩, rfl⟩
    constructor <;> linarith
  · rintro ⟨h0, h1⟩
    exact ⟨y - 1, ⟨by linarith, by linarith⟩, by ring⟩

example : (fun x : ℝ => x ^ 2) '' Set.Icc (-1) 1 = Set.Icc 0 1 := by
  ext y
  simp only [Set.mem_image, Set.mem_Icc]
  constructor
  · rintro ⟨x, ⟨h0, h1⟩, rfl⟩
    constructor <;> nlinarith
  · rintro ⟨h0, h1⟩
    refine ⟨Real.sqrt y, ⟨?_, ?_⟩, Real.sq_sqrt h0⟩
    · linarith [Real.sqrt_nonneg y]
    · rw [Real.sqrt_le_one]
      exact h1
```

2 番目の証明では、`nlinarith` は、積 $(1 - x)(1 + x) \ge 0$ を使用して、$-1 \le x \le 1$ から $x^2 \le 1$ を証明します。
:::

::: solution exr:sfq-comp-injective
```lean
example (α β γ : Type) (f : β → γ) (g : α → β)
    (hf : Function.Surjective f) (hg : Function.Surjective g) :
    Function.Surjective (f ∘ g) := by
  intro c
  obtain ⟨b, rfl⟩ := hf c
  obtain ⟨a, rfl⟩ := hg b
  exact ⟨a, rfl⟩

example (α β γ : Type) (f : α → β) (g : β → γ)
    (h : Function.Injective (g ∘ f)) : Function.Injective f := by
  intro a₁ a₂ hf
  apply h
  show g (f a₁) = g (f a₂)
  rw [hf]
```

たとえば、`f` が 1 つの項を持つ型の 1 つの要素を `0 : ℕ` に送信し、`g : ℕ → ℕ` を定数とします。次に、`g ∘ f` には 1 つの要素を持つドメインがあるため、単射的ですが、`g` は単射的ではありません。
:::

::: solution exr:sfq-bool-equiv
```lean
def F4.boolFin : Bool ≃ Fin 2 where
  toFun b := if b then 1 else 0
  invFun k := decide (k = 1)
  left_inv b := by cases b <;> rfl
  right_inv k := by fin_cases k <;> rfl

#eval F4.boolFin true
#eval F4.boolFin.symm 0
```

```text
1
false
```

各ケースは閉じた項での計算であるため、`rfl` がそれを証明します。
:::

::: solution exr:sfq-odd-sum
```lean
theorem F4.odd_sum (n : ℕ) : ∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2 := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, ih]
    ring
```

書き換え後の目標は、可換環の恒等である `k ^ 2 + (2 * k + 1) = (k + 1) ^ 2` です。
:::

::: solution exr:sfq-finite-set
```lean
example : {n : ℕ | n ^ 2 < 50}.Finite := by
  apply (Set.finite_lt_nat 8).subset
  intro n hn
  have hn' : n ^ 2 < 50 := hn
  show n < 8
  by_contra h
  have h8 : 8 ≤ n := not_lt.mp h
  nlinarith
```

$n \ge 8$ の場合、$n^2 \ge 64$、`nlinarith` は、`h8` のこの積を自分自身と検索します。
:::

::: solution exr:sfq-subtype-injon
```lean
example : Set.InjOn (fun x : ℝ => x ^ 2) {x | x ≤ 0} := by
  intro x hx y hy h
  have hx' : x ≤ 0 := hx
  have hy' : y ≤ 0 := hy
  simp only at h
  nlinarith [sq_nonneg (x - y), sq_nonneg (x + y)]

example : Set.MapsTo (fun x : ℝ => x ^ 2) {x | x ≤ 0} {x | 0 ≤ x} := by
  intro x _
  show (0 : ℝ) ≤ x ^ 2
  positivity
```

セクション 8.5 の例はセット `{x | 0 ≤ x}` に関するものであり、あるセットの `Set.InjOn` は別のセットについては何も述べていません。どちらの証明も同じ考え方を使用しています。$x^2 = y^2$ は $(x - y)(x + y) = 0$ を与え、$x = y = 0$ の場合にのみ $x + y$ はゼロになります。
:::

::: solution exr:sfq-propext
```lean
theorem F4.or_false' (p : Prop) : (p ∨ False) = p :=
  propext ⟨fun h => h.elim id False.elim, fun h => Or.inl h⟩

theorem F4.or_false'' (p : Prop) : (p ∨ False) = p := by simp

#print axioms F4.or_false'
#print axioms F4.or_false''
```

```text
'F4.or_false'' depends on axioms: [propext]
'F4.or_false''' depends on axioms: [propext]
```

どちらの証明も `propext` を使用します。最初の証明は名前で、2 番目の証明は命題方程式である単純集合の補題 `or_false` 内にあります。
:::

::: solution exr:sfq-mod-add
セクション 8.6 の定義が最初にあります。

```lean
def F4.modRel (n : ℤ) : Setoid ℤ where
  r a b := a % n = b % n
  iseqv := ⟨fun _ => rfl, fun h => h.symm, fun h1 h2 => h1.trans h2⟩

def F4.Mod (n : ℤ) : Type := Quotient (F4.modRel n)

def F4.Mod.mk (n : ℤ) (a : ℤ) : F4.Mod n := Quotient.mk (F4.modRel n) a

def F4.Mod.add {n : ℤ} : F4.Mod n → F4.Mod n → F4.Mod n :=
  Quotient.lift₂ (fun a b => F4.Mod.mk n (a + b)) (by
    intro a₁ b₁ a₂ b₂ ha hb
    apply Quotient.sound
    exact Int.ModEq.add ha hb)

def F4.Mod.mul {n : ℤ} : F4.Mod n → F4.Mod n → F4.Mod n :=
  Quotient.lift₂ (fun a b => F4.Mod.mk n (a * b)) (by
    intro a₁ b₁ a₂ b₂ ha hb
    apply Quotient.sound
    exact Int.ModEq.mul ha hb)

example : F4.Mod.add (F4.Mod.mk 5 3) (F4.Mod.mk 5 4) = F4.Mod.mk 5 2 :=
  Quotient.sound rfl
example : F4.Mod.mul (F4.Mod.mk 5 3) (F4.Mod.mk 5 4) = F4.Mod.mk 5 2 :=
  Quotient.sound rfl
```

`Quotient.lift₂` の仮説には、関連する要素の 2 つのペア、`a₁ ≈ a₂` と `b₁ ≈ b₂` が必要です。例では、`Quotient.sound` には `7 % 5 = 2 % 5` と `12 % 5 = 2 % 5` が必要で、`rfl` は両方を計算します。
:::

::: solution exr:sfq-frac-add
```lean
structure F4.Frac where
  num : ℤ
  den : ℤ
  den_ne : den ≠ 0

def F4.fracRel : Setoid F4.Frac where
  r p q := p.num * q.den = q.num * p.den
  iseqv := by
    refine ⟨fun p => rfl, fun h => h.symm, ?_⟩
    intro p q r h1 h2
    have hq := q.den_ne
    have : (p.num * r.den) * q.den = (r.num * p.den) * q.den := by
      linear_combination r.den * h1 + p.den * h2
    exact mul_right_cancel₀ hq this

def F4.Q : Type := Quotient F4.fracRel

def F4.Q.add : F4.Q → F4.Q → F4.Q :=
  Quotient.lift₂
    (fun p q => Quotient.mk F4.fracRel
      ⟨p.num * q.den + q.num * p.den, p.den * q.den, mul_ne_zero p.den_ne q.den_ne⟩)
    (by
      intro p₁ q₁ p₂ q₂ hp hq
      apply Quotient.sound
      change (p₁.num * q₁.den + q₁.num * p₁.den) * (p₂.den * q₂.den)
        = (p₂.num * q₂.den + q₂.num * p₂.den) * (p₁.den * q₁.den)
      have hp' : p₁.num * p₂.den = p₂.num * p₁.den := hp
      have hq' : q₁.num * q₂.den = q₂.num * q₁.den := hq
      linear_combination (q₁.den * q₂.den) * hp' + (p₁.den * p₂.den) * hq')
```

F1 は一度に 1 ペアを変更し、`Quotient.lift₂` は一度に両方の変更を要求します。 `change` 行は、目標を整数の方程式として示します。 2 つの仮説を適切な分母の積で乗算すると合計され、`linear_combination` はこれを `ring` でチェックします。
:::

::: solution exr:sfq-pigeonhole
```lean
open Finset in
example (s : Finset ℕ) (hs : s.card = 6) :
    ∃ x ∈ s, ∃ y ∈ s, x ≠ y ∧ (5 : ℤ) ∣ (x : ℤ) - y := by
  have hc : (range 5).card < s.card := by simp [hs]
  have hmap : ∀ a ∈ s, a % 5 ∈ range 5 := by
    intro a _
    exact mem_range.2 (Nat.mod_lt a (by norm_num))
  obtain ⟨x, hx, y, hy, hne, hxy⟩ := exists_ne_map_eq_of_card_lt_of_maps_to hc hmap
  have h' : x % 5 = y % 5 := hxy
  exact ⟨x, hx, y, hy, hne, by omega⟩

example : ¬ ∃ x ∈ Finset.range 5, ∃ y ∈ Finset.range 5, x ≠ y ∧ x % 5 = y % 5 := by
  decide
```

穴は残りの5つです。 `omega` は、`%` と `∣` を数値で知っているので、剰余の方程式を割り算に変換します。 (b) では、5 未満の各数値はそれ自体の剰余であり、`decide` は 25 個のペアをチェックします。
:::

::: solution exr:sfq-parity-equiv
これは、@exr:sfq-mod-add のソリューションの定義を使用します。

```lean
def F4.parity : F4.Mod 2 ≃ Bool where
  toFun := Quotient.lift (fun a => decide (a % 2 = 1)) (by
    intro a b h
    have h' : a % 2 = b % 2 := h
    simp only [h'])
  invFun b := F4.Mod.mk 2 (if b then 1 else 0)
  left_inv q := by
    induction q using Quotient.ind with
    | _ a =>
      apply Quotient.sound
      show (if decide (a % 2 = 1) then (1 : ℤ) else 0) % 2 = a % 2
      rcases Int.emod_two_eq_zero_or_one a with h | h <;> simp [h]
  right_inv b := by
    cases b <;> rfl
```

`left_inv` の場合は、`a` のクラスを戻す必要があります。 `Quotient.sound` はこれを剰余の方程式に還元し、`a % 2` の 2 つのケースで終了します。 `right_inv` の場合、リフトは `0` および `1` のクラスに基づいて計算されます。
:::

::: solution exr:sfq-multiset-sum
```lean
def F4.mlen : Multiset ℕ → ℕ :=
  Quotient.lift (fun l : List ℕ => l.length) (by
    intro l₁ l₂ h
    exact List.Perm.length_eq h)

example : F4.mlen ([3, 1, 4] : Multiset ℕ) = 3 := rfl

example : ¬ ∀ l₁ l₂ : List ℕ, l₁.Perm l₂ → l₁.head? = l₂.head? := by
  intro h
  have := h [1, 2] [2, 1] (List.Perm.swap 2 1 [])
  simp at this
```

リスト `[1, 2]` および `[2, 1]` は 1 つのマルチセットを提供し、それらの最初のエントリは `1` および `2` です。したがって、`Quotient.lift` の証明はなく、Mathlib にはマルチセットに対する関数「最初の要素」がありません。
:::

::: solution exr:sfq-funext
```lean
theorem F4.funext' {α : Type} {β : α → Type} {f g : (x : α) → β x}
    (h : ∀ x, f x = g x) : f = g := by
  let r : ((x : α) → β x) → ((x : α) → β x) → Prop := fun f g => ∀ x, f x = g x
  let app (q : Quot r) (x : α) : β x := Quot.lift (fun f => f x) (fun _ _ h => h x) q
  show app (Quot.mk r f) = app (Quot.mk r g)
  exact congrArg app (Quot.sound h)

#print axioms F4.funext'
```

```text
'F4.funext'' depends on axioms: [Quot.sound]
```

`app (Quot.mk r f)` は `fun x => f x` (つまり `f`) を計算するため、`show` 行は受け入れられます。この証明は、セクション 8.7 に掲載されているLean コアの `funext` の証明であり、*Lean 4 の定理証明* の商に関する章で説明されています。
:::

::: solution exr:sfq-cantor
```lean
theorem F4.cantor {α : Type} (f : α → Set α) : ¬ Function.Surjective f := by
  intro hf
  obtain ⟨a, ha⟩ := hf {x | x ∉ f x}
  have h1 : a ∈ f a ↔ a ∉ f a := by
    constructor
    · intro h
      rw [ha] at h
      exact h
    · intro h
      rw [ha]
      exact h
  by_cases h : a ∈ f a
  · exact (h1.1 h) h
  · exact h (h1.2 h)

#check @Function.cantor_surjective
```

```text
@Function.cantor_surjective : ∀ {α : Type u_1} (f : α → Set α), ¬Function.Surjective f
```

セット `{x | x ∉ f x}` は、F1 のセット $D$ です。 `f a` がその集合である場合、`a ∈ f a` はその否定に相当し、どちらの場合も矛盾が生じます。 Mathlib のステートメントは、どのユニバースの型でも同じです。
:::
