---
title: カーネルとイメージ
---

A1 は、$T$ のカーネルを $T$ が $\mathbf{0}$ に送信するベクトルのセットとして定義し、イメージを $T$ (@def:kernel および @def:image) の値のセットとして定義します。次に、両方が部分空間であり、カーネルが $\{\mathbf{0}\}$ の場合、$T$ が単射的であることが証明されます。このセクションでは、Lean で同様のことを行い、その結果を Mathlib の `LinearMap.ker` および `LinearMap.range` と比較します。

## カーネルとイメージのセット

A1に従い、最初にカーネルとイメージをセットとして定義します。第 8 章では、セットが述語であり、`{v | ...}` という表記によってそれが構築されることを示しました。

::: definition def:fla-kernel (Kernel, formal) {lean="none: the definition kernel of this chapter, below"}
`T : V →ₗ[K] W` の場合、セット `kernel T : Set V` は `{v | T v = 0}` です。 @def:kernel を形式化します。
:::

::: definition def:fla-image (Image, formal) {lean="none: the definition image of this chapter, below"}
`T : V →ₗ[K] W` の場合、セット `image T : Set W` は `{w | ∃ v, T v = w}` です。 @def:image を形式化します。
:::

```lean
variable {K V W : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W]

namespace F4

def kernel (T : V →ₗ[K] W) : Set V := {v | T v = 0}

def image (T : V →ₗ[K] W) : Set W := {w | ∃ v, T v = w}
```

## どちらも亜空間です

A1 は、部分空間テスト @thm:subspace-test を使用してセットが部分空間であることを示します。これには $\mathbf{0}$ が含まれており、和とスカラー倍数で閉じられます。 3 つの条件を 1 つの述語 `IsSubspace K S` として書き、それを使って @prop:kernel-image-subspaces を記述します。

::: theorem thm:fla-kernel-image-subspaces (Kernel and image are subspaces, formal) {lean="none: the theorem kernel_image_subspaces of this chapter, below"}
各 `T : V →ₗ[K] W` については、`IsSubspace K (kernel T)` と `IsSubspace K (image T)` の両方が成立します。 @prop:kernel-image-subspaces を形式化します。
:::

```lean
variable (K) in
def IsSubspace {X : Type*} [AddCommGroup X] [Module K X] (S : Set X) : Prop :=
  (0 : X) ∈ S ∧ (∀ u v, u ∈ S → v ∈ S → u + v ∈ S) ∧ ∀ (c : K) v, v ∈ S → c • v ∈ S

theorem kernel_image_subspaces (T : V →ₗ[K] W) :
    IsSubspace K (kernel T) ∧ IsSubspace K (image T) := by
  refine ⟨⟨map_zero T, ?_, ?_⟩, ⟨⟨0, map_zero T⟩, ?_, ?_⟩⟩
  · intro u v hu hv
    have hu' : T u = 0 := hu
    have hv' : T v = 0 := hv
    show T (u + v) = 0
    rw [map_add, hu', hv', add_zero]
  · intro c v hv
    have hv' : T v = 0 := hv
    show T (c • v) = 0
    rw [map_smul, hv', smul_zero]
  · rintro _ _ ⟨u, rfl⟩ ⟨v, rfl⟩
    exact ⟨u + v, map_add T u v⟩
  · rintro c _ ⟨v, rfl⟩
    exact ⟨c • v, map_smul T c v⟩
```

証明には、A1 の 4 つのケース (和と倍数、カーネルとイメージ) があります。カーネルの場合、`have hu' : T u = 0 := hu` 行は計算によってメンバーシップを展開し、戦術 `show` は目標に対して同じことを行います。この画像の場合、セクション 8.2 のパターン `⟨u, rfl⟩` はメンバーシップ `∃ u, T u = w` を分解し、`w` を `T u` に置き換えます。

## 集合から部分空間へ

述語 `IsSubspace` は私たちのものです。 Mathlib では、`V` の部分空間は、構造 `Submodule K V` の項です。つまり、3 つの閉包証明を持つ集合 `carrier` です。私たちの定理はまさにこれらの証明を与えるので、カーネルは `Submodule` になります。

```lean
def kerSub (T : V →ₗ[K] W) : Submodule K V where
  carrier := kernel T
  zero_mem' := (kernel_image_subspaces T).1.1
  add_mem' := (kernel_image_subspaces T).1.2.1 _ _
  smul_mem' := (kernel_image_subspaces T).1.2.2

def rangeSub (T : V →ₗ[K] W) : Submodule K W where
  carrier := image T
  zero_mem' := (kernel_image_subspaces T).2.1
  add_mem' := (kernel_image_subspaces T).2.2.1 _ _
  smul_mem' := (kernel_image_subspaces T).2.2.2

example (T : V →ₗ[K] W) : kerSub T = LinearMap.ker T := rfl

example (T : V →ₗ[K] W) : rangeSub T = LinearMap.range T := by
  ext w
  rfl
```

最初の `example` は、計算により、私たちのカーネルが Mathlib のカーネルであることを示しています。 2 つの部分空間は、それらのキャリアが等しい場合に等しく、両方のキャリアが `{v | T v = 0}` に展開されます。 2 番目の関数では、最初に `ext` が必要です。これは、Mathlib が `T` の下に空間全体 `⊤` のイメージとして `LinearMap.range T` を構築するためです。これは、同じメンバーの別の用語です。今後、ファイルは、Mathlib に多くの補題を持つ `LinearMap.ker T` と `LinearMap.range T` を使用します。

## 例

@fig:fla-kernel-image は、$T \colon \mathbb{R}^3 \to \mathbb{R}^2$ と $T(x, y, z) = (x + y,\, 2x + 2y)$ のマップを示します。そのカーネルは平面 $x + y = 0$ で、そのイメージは $(1, 2)$ を通るラインです。 Lean は両方のメンバーを確認できます。セクション 9.4 で説明されているように、マップは行列とベクトルの積であり、`fin_cases` はベクトルの方程式を一度に 1 座標ずつチェックします。

::: figure fig:fla-kernel-image {fig=f4-fla-kernel-image width=1.0}
マップは$T(x, y, z) = (x + y, 2x + 2y)$。左: $\mathbb{R}^3$ では、平面 $x + y = 0$ は `LinearMap.ker T` であり、ベクトル $(1, -1, 5)$ はその中にあります。右: $\mathbb{R}^2$ では、$(1, 2)$ を通る線は `LinearMap.range T` です。左側の点 $(1, 0, 0)$ は、右側の点 $(1, 2)$ に行きます。飛行機全体が原点へ向かいます。
:::

```lean
noncomputable def T3 : (Fin 3 → ℝ) →ₗ[ℝ] (Fin 2 → ℝ) :=
  Matrix.mulVecLin !![1, 1, 0; 2, 2, 0]

example : ![1, -1, 5] ∈ LinearMap.ker T3 := by
  rw [LinearMap.mem_ker]
  ext i
  fin_cases i <;> simp [T3]

example : ![1, 2] ∈ LinearMap.range T3 := ⟨![1, 0, 0], by
  ext i
  fin_cases i <;> simp [T3]⟩
```

Mathlib の実数は計算されないため、定義は `noncomputable` です。証明には計算は必要ありません。`simp` は書き換えることによって各座標を評価します。

## 単射マップ

この部分の最終定理は @prop:kernel-injective です。Leanでは、`{0}` は 1 つの要素 `0` を含むセットです。

::: theorem thm:fla-kernel-injective (Injective exactly when the kernel is zero, formal) {lean="none: the theorem kernel_injective of this chapter, below"}
`T : V →ₗ[K] W`、`Function.Injective T ↔ kernel T = {0}`ごとに。 @prop:kernel-injective を形式化します。
:::

```lean
theorem kernel_injective (T : V →ₗ[K] W) :
    Function.Injective T ↔ kernel T = {0} := by
  constructor
  · intro h
    ext v
    constructor
    · intro hv
      have hv' : T v = T 0 := by rw [map_zero]; exact hv
      exact h hv'
    · intro hv
      rw [Set.mem_singleton_iff] at hv
      rw [hv]
      exact map_zero T
  · intro h u v huv
    have hk : u - v ∈ kernel T := by
      show T (u - v) = 0
      rw [map_sub, huv, sub_self]
    rw [h, Set.mem_singleton_iff] at hk
    exact sub_eq_zero.mp hk

end F4
```

証明は A1 に 1 行ずつ続きます。 $T$ が単射で $T\mathbf{v} = \mathbf{0} = T\mathbf{0}$ の場合は、$\mathbf{v} = \mathbf{0}$ になります。逆に、$T\mathbf{u} = T\mathbf{v}$ の場合、$\mathbf{u} - \mathbf{v}$ はカーネル内にあるため、$\mathbf{0}$ になります。 Mathlib には、`LinearMap.ker_eq_bot : LinearMap.ker f = ⊥ ↔ Function.Injective f` の形式で同じ定理があります。そこでは、ゼロ部分空間は `⊥` であり、部分空間の格子の最小要素です。

::: check chk:fla-kernel-image
1. `kerSub T = LinearMap.ker T` は `rfl` であるのに、なぜ `rangeSub T = LinearMap.range T` には `ext` が必要なのでしょうか?
2. `![1, 2]` が画像内にあることを示すために、Leanは 2 番目の `example` で `ℝ³` のどのベクトルを必要としますか?機能するものをもう1つ与えてください。
3. `kernel_injective` で、Mathlib の補題は `T (u - v)` を `T u - T v` に変換しますか?セクション 9.2 のどの補題を置き換えるものですか?
:::
