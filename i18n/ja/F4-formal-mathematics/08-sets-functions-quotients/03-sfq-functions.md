---
title: 射出、全射、等価
---

第 1 章と同様、Leanの関数は `α → β` 型の項です。このセクションでは、Leanのセクション 5.4 の F1 のプロパティについて説明し、F1 のセクション 10.9 でデータとして全単射を与えるために使用される構造 `Equiv` と一致します。新しいポイントは、全単射関数から `Equiv` へのステップです。これには選択公理が必要です。

## 3つのプロパティ

Mathlib は、名前空間 `Function` で 3 つのプロパティを定義します。

```lean
#print Function.Injective
#print Function.Surjective
#print Function.Bijective
```

```text
def Function.Injective.{u_1, u_2} : {α : Sort u_1} → {β : Sort u_2} → (α → β) → Prop :=
fun {α} {β} f => ∀ ⦃a₁ a₂ : α⦄, f a₁ = f a₂ → a₁ = a₂
def Function.Surjective.{u_1, u_2} : {α : Sort u_1} → {β : Sort u_2} → (α → β) → Prop :=
fun {α} {β} f => ∀ (b : β), ∃ a, f a = b
def Function.Bijective.{u₁, u₂} : {α : Sort u₁} → {β : Sort u₂} → (α → β) → Prop :=
fun {α} {β} f => Function.Injective f ∧ Function.Surjective f
```

F1の@def:injective、@def:surjective、@def:bijectiveです。括弧 `⦃a₁ a₂⦄` は 2 つの引数を厳密に暗黙的にします。Lean は、方程式 `f a₁ = f a₂` の証明が続く場合にのみそれらを埋めます。したがって、`hf : Function.Injective f` と `h : f x = f y` の場合、`hf h` という用語は `x = y` を証明します。

これは F1 の @prop:comp-injective で、インジェクションの複合体はインジェクティブです。

```lean
example (α β γ : Type) (f : β → γ) (g : α → β)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    Function.Injective (f ∘ g) := by
  intro a₁ a₂ h
  exact hg (hf h)
```

仮説 `h : (f ∘ g) a₁ = (f ∘ g) a₂` は、定義上、`f (g a₁) = f (g a₂)` です。次に`hf h : g a₁ = g a₂`、その中の`hg`が`a₁ = a₂`になります。 Mathlib では、この補題を `Function.Injective.comp` と呼びます。

具体的なマップの単射を証明するには、方程式を仮定してそれを解きます。全射を証明するには、@ex:fun-surjective-linear で F1 が行ったように、入力に名前を付けます。

```lean
example : Function.Injective (fun x : ℤ => x + 1) := by
  intro a b h
  simpa using h

example : Function.Surjective (fun x : ℤ => x + 1) := by
  intro b
  exact ⟨b - 1, by simp⟩

example : ¬ Function.Surjective (fun n : ℕ => n + 1) := by
  intro h
  obtain ⟨n, hn⟩ := h 0
  simp at hn
```

最後の証明では、`h 0` は `n + 1 = 0` で `n` を与え、`simp` はこの方程式が `ℕ` で偽であることを知っています。同じマップは、`ℤ` では全射的ですが、`ℕ` ではありません。F1 の @pit:fun-domain-codomain-matter のように、マップのタイプはステートメントの一部です。

## 等価物

`Function.Bijective f` の証明では、各 `b` に入力があることが示されていますが、入力が関数として与えられるわけではありません。 Mathlib は全単射を両方向を保持する構造として保持します。

::: definition def:sfq-equiv (Bundled bijection) {lean="none: the structure Equiv of Mathlib, printed below"}
タイプ `α` および `β` の場合、**バンドルされた全単射** `e : α ≃ β` は、構造 `Equiv α β` の項です。これはマップ `e.toFun : α → β`、マップ `e.invFun : β → α` を保持し、各マップが他のマップを元に戻すことを `left_inv` および `right_inv` で証明します。
:::

```lean
#print Equiv
```

```text
structure Equiv.{u_1, u_2} (α : Sort u_1) (β : Sort u_2) : Sort (max (max 1 u_1) u_2)
number of parameters: 2
fields:
  Equiv.toFun : α → β
  Equiv.invFun : β → α
  Equiv.left_inv : Function.LeftInverse self.invFun self.toFun := by
    intro;
      first
      | rfl
      | ext <;> rfl
  Equiv.right_inv : Function.RightInverse self.invFun self.toFun := by
    intro;
      first
      | rfl
      | ext <;> rfl
constructor:
  Equiv.mk.{u_1, u_2} {α : Sort u_1} {β : Sort u_2} (toFun : α → β) (invFun : β → α)
    (left_inv : Function.LeftInverse invFun toFun := by intro;
      first
      | rfl
      | ext <;> rfl)
    (right_inv : Function.RightInverse invFun toFun := by intro;
      first
      | rfl
      | ext <;> rfl) :
    α ≃ β
```

`:=` の後のフィールドにはデフォルトの証明があります。これらを省略すると、Lean は `rfl` を試行します。ここでは、整数を 1 だけシフトし、その逆を示します。

```lean
def F4.shift : ℤ ≃ ℤ where
  toFun x := x + 1
  invFun x := x - 1
  left_inv x := by simp
  right_inv x := by simp

#eval F4.shift 5
#eval F4.shift.symm 5
#eval (F4.shift.trans F4.shift) 5
```

```text
6
4
7
```

`Equiv` は関数を強制法するため、`F4.shift 5` は `toFun` を適用します。インバースは `F4.shift.symm`、`F4.shift.trans F4.shift` はコンポジットです。 @fig:sfq-equiv は 2 つのマップと 2 つのプルーフを描画します。

::: figure fig:sfq-equiv {fig=f4-sfq-equiv width=1.0}
同等の`F4.shift : ℤ ≃ ℤ`。実線の矢印は `toFun` (1 を加算)、点線の矢印は `invFun` (1 を減算) です。フィールド `left_inv` は、右に移動してから戻ると最初に戻ることを示し、`right_inv` は戻って右に移動することを示します。
:::

`Equiv` はデータであり、命題ではありません。 `α ≃ β` の 2 つの項は異なる場合があります。`ℤ ≃ ℤ` は恒等、シフト、否定を保持し、それらはすべて異なる等価です。補題 `Equiv.ext` は、写像 `toFun` が各点で等しい場合、2 つの等価性が等しいことを示します。

## 全単射から等価性へ

F1 は @thm:bijective-iff-inverse を証明しました: 関数は逆関数を持つ場合に正確に全単射になります。 Lean では、逆関数から全単射への方向が、指定されたマップに関する証明になります。他の方向では、逆マップを構築する必要があります。

::: theorem thm:sfq-bijective-equiv (全単射は等価性を与える)
`f : α → β` を全単射とします。次に、すべての `a` に対して `e a = f a` を含む `e : α ≃ β` があります。
:::

::: proof
各 `b` について、全射により `∃ a, f a = b` の証明が得られます。 `Classical.choose` として選択した公理は、この証明から入力を受け取ります。 `invFun b` をその入力とします。次に、`Classical.choose_spec`による`f (invFun b) = b`、つまり`right_inv`です。 `left_inv` の場合、入力 `invFun (f a)` は `a` と同じイメージを持つため、単射により `a` になります。 ∎
:::

Leanにおける証明は次の定義です。

```lean
noncomputable def F4.ofBij {α β : Type} (f : α → β) (hf : Function.Bijective f) :
    α ≃ β where
  toFun := f
  invFun b := Classical.choose (hf.2 b)
  left_inv a := hf.1 (Classical.choose_spec (hf.2 (f a)))
  right_inv b := Classical.choose_spec (hf.2 b)

example {α β : Type} (f : α → β) (hf : Function.Bijective f) (a : α) :
    F4.ofBij f hf a = f a := rfl

#print axioms F4.ofBij
```

```text
'F4.ofBij' depends on axioms: [Classical.choice]
```

`noncomputable` という単語が必要です。それがなければ、Leanはその定義を拒否します。

```text
error(lean.dependsOnNoncomputable): failed to compile definition, consider marking it as 'noncomputable' because it depends on 'Classical.choose', which is 'noncomputable'
```

ステートメント `∃ a, f a = b` は命題であり、証明の無関係性 (セクション 3.7) により、その証明はすべて等しいです。したがって、そこから証人を読み取るプログラムはなく、`Classical.choose` には、`#eval` が実行できるコードがありません。 Mathlib では、この構造は `Equiv.ofBijective` となります。 `F4.shift` のように、逆数を数式として書くことができる場合は、`Equiv` を手動で書きます。その後、計算され、`#eval` が機能します。

Mathlib には、その範囲に単射写像の逆関数 `Function.invFun` もありますが、これも選択によります。空ではない `α` と単射的 `f` の場合、補題 `Function.leftInverse_invFun` は `Function.invFun f (f a) = a` となります。

タイプ `Fin 2 × Fin 3` と `Fin 6` のペアには両方とも 6 つの項があります。明示的な等価性では、ペア `(a, b)` が数値 `3a + b` として書き込まれ、数値 `k` がその商と 3 による剰余のペアとして書き込まれます。

```lean
def F4.e : Fin 2 × Fin 3 ≃ Fin 6 where
  toFun p := ⟨3 * p.1.val + p.2.val, by omega⟩
  invFun k := (⟨k.val / 3, by omega⟩, ⟨k.val % 3, by omega⟩)
  left_inv p := by
    obtain ⟨⟨a, ha⟩, ⟨b, hb⟩⟩ := p
    ext <;> simp <;> omega
  right_inv k := by
    obtain ⟨k, hk⟩ := k
    ext
    simp
    omega

#eval F4.e (1, 2)
#eval F4.e.symm 4
```

```text
5
(1, 1)
```

`a < 2` および `b < 3` からの `3 * a + b < 6` など、各 `by omega` は限界を証明します。 Mathlib は、すべてのサイズに対して `finProdFinEquiv` と同じ同等性を持っています。

::: check chk:sfq-functions
1. `hf : Function.Injective f` と `h : f 2 = f 5` の場合、`hf h` は何を証明しますか?
2. `F4.ofBij` は `noncomputable` でなければならないのに、`F4.shift` はそうでないのはなぜですか?
3. マップ `fun n : ℕ => 2 * n` は単射ですか?全主観的ですか？全射の証明に必要な入力、または入力のない値を与えます。
:::
