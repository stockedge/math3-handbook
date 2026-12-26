---
title: 画像とプリ画像
---

F1、セクション 5.2 では、関数の下にある集合のイメージ $f(S)$ とプリイメージ $f^{-1}(T)$ を定義し、それらの法則を証明しました。このセクションでは、無駄のない形式を示し、法則を再度証明し、ほとんどの法則が必要とする証明の 1 つのパターンを示します。

## 2 つの定義

`f : α → β`、`s : Set α`、および `t : Set β` の場合、Mathlib はイメージに `f '' s` を書き込み、プリイメージに `f ⁻¹' t` を書き込みます。マーク `''` および `⁻¹'` は、値 `f x` および逆関数と区別します。ピンの定義は次のとおりです。

```lean
#print Set.image
#print Set.preimage
```

```text
def Set.image.{u, v} : {α : Type u} → {β : Type v} → (α → β) → Set α → Set β :=
fun {α} {β} f s => {x | ∃ a ∈ s, f a = x}
@[implicit_reducible] def Set.preimage.{u, v} : {α : Type u} → {β : Type v} → (α → β) → Set β → Set α :=
fun {α} {β} f s => {x | f x ∈ s}
```

F1の@def:fun-imageと@def:preimageです。 `s`の画像は`x`と`f a = x`のような`a ∈ s`のセットです。 `t`のプリ画像は`x`と`f x ∈ t`のセットです。 @fig:sfq-image-preimage は、2 つの小さなセット間のマップの両方を示します。

::: figure fig:sfq-image-preimage {fig=f4-sfq-image-preimage width=1.0}
同じマップ `f` の下にある画像とプリ画像。左: セット `s = {1, 3}` とそのイメージ `f '' s = {a, b}`。右: セット `t = {a, d}` とそのプリイメージ `f ⁻¹' t = {1, 2}`。 `d` にマップされる要素がないため、プリイメージの画像は `t` よりも小さい `{a}` になります。
:::

`f` の範囲は、そのすべての値のセットである `Set.range f` です。全体型のイメージです：`Set.image_univ`は`f '' Set.univ = Set.range f`となります。

## 証明の一つのパターン

`y ∈ f '' s` を証明するには、`s` の要素と方程式を与えます。 `hy : y ∈ f '' s` を使用するには、`x`、プルーフ `hx : x ∈ s`、プルーフ `f x = y` に分解します。 `rintro` のパターン `rfl` はさらに多くのことを行います。あらゆる場所で `y` を `f x` に置き換えます。 F1 の @prop:fun-image-preimage が最初に含まれるのは次のとおりです。

```lean
example (α β : Type) (f : α → β) (t : Set β) : f '' (f ⁻¹' t) ⊆ t := by
  rintro y ⟨x, hx, rfl⟩
  exact hx
```

`rintro` の後の目標は `f x ∈ t` であり、`hx : x ∈ f ⁻¹' t` はプリイメージの定義による同じ記述です。 2 番目のインクルードは、イメージ内のメンバーシップを構築します。

```lean
example (α β : Type) (f : α → β) (s : Set α) : s ⊆ f ⁻¹' (f '' s) := by
  intro x hx
  exact ⟨x, hx, rfl⟩
```

ゴール `x ∈ f ⁻¹' (f '' s)` は `f x ∈ f '' s` を意味し、トリプル `⟨x, hx, rfl⟩` は要素 `x`、それが `s` にあるという証明、および `f x = f x` の証明を与えます。

## 法律

::: theorem thm:sfq-image-preimage (イメージとプリイメージの法則)
`f : α → β`、`s s₁ s₂ : Set α`、`t t₁ t₂ : Set β` とします。それから：

1. `f '' (f ⁻¹' t) ⊆ t` および `s ⊆ f ⁻¹' (f '' s)`;
2. `f ⁻¹' (t₁ ∪ t₂) = f ⁻¹' t₁ ∪ f ⁻¹' t₂` および `f ⁻¹' (t₁ ∩ t₂) = f ⁻¹' t₁ ∩ f ⁻¹' t₂`;
3. `f ⁻¹' tᶜ = (f ⁻¹' t)ᶜ`;
4. `f '' (s₁ ∪ s₂) = f '' s₁ ∪ f '' s₂`;
5. `f '' (s₁ ∩ s₂) ⊆ f '' s₁ ∩ f '' s₂`。
:::

::: proof
パート 1 は上記で証明されています。 F1 が説明しているように、パート 2 と 3 は定義上当てはまります。プリイメージのメンバーシップは `f x` のメンバーシップであるため、各 `∨`、`∧`、および `¬` は通過します。 Lean は `rfl` を証拠として受け入れます。

```lean
example (α β : Type) (f : α → β) (t₁ t₂ : Set β) :
    f ⁻¹' (t₁ ∩ t₂) = f ⁻¹' t₁ ∩ f ⁻¹' t₂ := rfl
example (α β : Type) (f : α → β) (t₁ t₂ : Set β) :
    f ⁻¹' (t₁ ∪ t₂) = f ⁻¹' t₁ ∪ f ⁻¹' t₂ := rfl
```

パート 4 では、両方向の証明のパターンが必要です。

```lean
example (α β : Type) (f : α → β) (s₁ s₂ : Set α) :
    f '' (s₁ ∪ s₂) = f '' s₁ ∪ f '' s₂ := by
  ext y
  constructor
  · rintro ⟨x, hx | hx, rfl⟩
    · exact Or.inl ⟨x, hx, rfl⟩
    · exact Or.inr ⟨x, hx, rfl⟩
  · rintro (⟨x, hx, rfl⟩ | ⟨x, hx, rfl⟩)
    · exact ⟨x, Or.inl hx, rfl⟩
    · exact ⟨x, Or.inr hx, rfl⟩
```

パート5は@exr:sfq-image-lawsです。 ∎
:::

Mathlib では、パーツは `Set.image_preimage_subset`、`Set.subset_preimage_image`、`Set.preimage_union`、`Set.preimage_inter`、`Set.preimage_compl`、`Set.image_union`、`Set.image_inter_subset` です。名前はセクション 5.5 の規則に従います。名前はステートメントの左側を読み取り、`subset` は包含をマークします。

パート 5 は包含であり、方程式ではありません。定数マップはそれを示しています。セット `{0}` と `{1}` には空の交差がありますが、それぞれにはイメージ `{0}` があります。

```lean
example : ∃ (s₁ s₂ : Set ℕ),
    (fun _ : ℕ => 0) '' (s₁ ∩ s₂) ≠ (fun _ : ℕ => 0) '' s₁ ∩ (fun _ : ℕ => 0) '' s₂ := by
  refine ⟨{0}, {1}, ?_⟩
  intro h
  have : (0 : ℕ) ∈ (fun _ : ℕ => 0) '' ({0} ∩ {1}) := by
    rw [h]
    exact ⟨⟨0, rfl, rfl⟩, ⟨1, rfl, rfl⟩⟩
  obtain ⟨x, ⟨h0, h1⟩, -⟩ := this
  simp at h0 h1
  omega
```

この証明では方程式 `h` を仮定し、`0` が左側にあることを示し、そのメンバーシップを分解します。 `x = 0` と `x = 1` で `x` が得られ、`omega` で矛盾が見つかります。

## コンクリートセットのイメージ

具体的なマップと具体的なセットの場合、イメージは計算です。 $x \mapsto 2x$ の下の $[0, 1]$ 区間のイメージは $[0, 2]$ です。

```lean
example : (fun x : ℝ => 2 * x) '' Set.Icc 0 1 = Set.Icc 0 2 := by
  ext y
  simp only [Set.mem_image, Set.mem_Icc]
  constructor
  · rintro ⟨x, ⟨h0, h1⟩, rfl⟩
    constructor <;> linarith
  · rintro ⟨h0, h1⟩
    exact ⟨y / 2, ⟨by linarith, by linarith⟩, by ring⟩
```

最初の方向では、値が $[0, 2]$ にあることを確認します。 2 番目の方向が実際の作業です。`y` ごとに、それにマップする要素 `y / 2` に名前を付けます。これは、$[0, 2]$ に対する全主観性の証明と同じ作業であり、@exr:sfq-interval-images はさらにそれを要求します。

::: check chk:sfq-images
1. `rintro y ⟨x, hx, rfl⟩` は目標 `f '' s ⊆ t` を使って何をしますか?
2. `f ⁻¹' (t₁ ∩ t₂) = f ⁻¹' t₁ ∩ f ⁻¹' t₂` は `rfl` によって証明されるのに、`f '' (s₁ ∪ s₂) = f '' s₁ ∪ f '' s₂` は証明されないのはなぜですか?
3. `f '' (s₁ ∩ s₂)` が `f '' s₁ ∩ f '' s₂` より小さい地図と 2 つのセットを与えてください。
:::
