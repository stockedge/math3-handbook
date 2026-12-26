---
title: 線形マップ
---

A1 は、@def:linear-map の線形マップ、つまり $T(\mathbf{u} + \mathbf{v}) = T\mathbf{u} + T\mathbf{v}$ および $T(c\mathbf{v}) = cT\mathbf{v}$ を含むマップ $T \colon V \to W$ を定義します。 Mathlib には線形マップがありますが、第 4 章で構造を構築したように、最初に独自のマップを構築します。これは、ライブラリが私たちのために行った設計上の選択を示しています。次に、私たちのマップと Mathlib のマップが同じであることを証明します。

## 独自の構造

線形マップは 2 つの証明を備えた関数です。構造体は 3 つの部分を保持します。

::: definition def:fla-linmap (Linear map, own version) {lean="none: the structure LinMap of this chapter, below"}
フィールド `K` と `K` 上のベクトル空間 `V` および `W` の場合、`LinMap K V W` の項は関数 `toFun : V → W` と 2 つの法則 `map_add` および `map_smul` の証明を保持します。 @def:linear-map を形式化します。
:::

```lean
variable {K V W U : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W] [AddCommGroup U] [Module K U]

namespace F4

structure LinMap (K V W : Type*) [Field K] [AddCommGroup V] [Module K V]
    [AddCommGroup W] [Module K W] where
  toFun : V → W
  map_add : ∀ u v, toFun (u + v) = toFun u + toFun v
  map_smul : ∀ (c : K) (v : V), toFun (c • v) = c • toFun v

namespace LinMap

instance : CoeFun (LinMap K V W) (fun _ => V → W) := ⟨LinMap.toFun⟩
```

セクション 4.6 で説明したように、`CoeFun` のインスタンスにより、`T.toFun v` に対して `T v` を書くことができます。フィールド `K` は、`LinMap` の明示的な引数です。これは、Lean が `V` および `W` からフィールドを見つけることができないためです。同じグループ `V` は、複数のフィールドにわたるベクトル空間である可能性があります。

同じ値を持つ 2 つの線形マップは等しいです。証明は構造の一部ですが、1 つの命題の 2 つの証明は証明の無関係性によって等しいため、関数のみが考慮されます。属性 `@[ext]` により、この補題が戦術 `ext` で使用可能になります。

```lean
@[ext] theorem ext {S T : LinMap K V W} (h : ∀ v, S v = T v) : S = T := by
  cases S
  cases T
  congr
  funext v
  exact h v
```

`cases` の後の目標は、`LinMap.mk` で構築された 2 つの構造の方程式です。戦術 `congr` はそれを関数の方程式に還元し、証明の方程式をそれ自体で閉じます。

## アイデンティティ、構成、そして最初のルール

アイデンティティは直線的であり、構成も直線的です。 A1の@prop:composition-linearです。 Lean では証明は定義です。構成されたマップを構築し、その中の 2 つの証明が A1 の証明です。

```lean
def id : LinMap K V V where
  toFun v := v
  map_add _ _ := rfl
  map_smul _ _ := rfl

def comp (S : LinMap K W U) (T : LinMap K V W) : LinMap K V U where
  toFun v := S (T v)
  map_add u v := by rw [T.map_add, S.map_add]
  map_smul c v := by rw [T.map_smul, S.map_smul]
```

@prop:linear-map-rules の最初の部分には、$T\mathbf{0} = \mathbf{0}$ と $T(-\mathbf{v}) = -T\mathbf{v}$ が記載されています。 A1 は、スカラーの法則から、$c = 0$ と $c = -1$ の両方を証明します。Lean証明でも同様のことが行われます。

```lean
theorem map_zero (T : LinMap K V W) : T 0 = 0 := by
  have h := T.map_smul 0 0
  rwa [zero_smul, zero_smul] at h

theorem map_neg (T : LinMap K V W) (v : V) : T (-v) = -T v := by
  have h := T.map_smul (-1) v
  rwa [neg_one_smul, neg_one_smul] at h

theorem map_sub (T : LinMap K V W) (u v : V) : T (u - v) = T u - T v := by
  rw [sub_eq_add_neg, T.map_add, T.map_neg, ← sub_eq_add_neg]
```

`map_zero` では、仮説 `h` は `T (0 • 0) = 0 • T 0` です。最初の `zero_smul` は、左側の `0 • 0` を `0` に変換し、2 つ目は、右側の `0 • T 0` を `0` に変換します。その後、`h` がゴールとなり、`rwa` がゴールを閉じます。線形結合のルール、@prop:linear-map-rules の最後の部分は、@exr:fla-linear-map-rules です。

## Mathlib の線形マップ

Mathlib は、線形マップのタイプを `V →ₗ[K] W` として書き込みます。これも同じ 3 つの部分からなる構造です。コマンド `#print LinearMap` はそのフィールドをリストします。Leanが印刷したものがここにあります。

```text
fields:
  AddHom.toFun : M → M₂
  AddHom.map_add' : ∀ (x y : M), self.toFun (x + y) = self.toFun x + self.toFun y
  MulActionHom.map_smul' : ∀ (m : R) (x : M), self.toFun (m • x) = σ m • self.toFun x
```

`LinMap` との 2 つの違いは、大規模なライブラリの設計を示しています。まず、`LinearMap` はより小さな構造を拡張します。つまり、合計を保持するマップの `AddHom` と、スカラー アクションを保持するマップの `MulActionHom` です。補助定理は、これらの小さな構造に対して一度証明され、その後線形マップにも当てはまります。第 2 に、スカラーの法則にはリング マップ `σ` があります。つまり、$T(m\mathbf{x}) = \sigma(m)\,T\mathbf{x}$ となります。このようなマップは半線形と呼ばれ、複素共役が主な例です。 `V →ₗ[K] W` という表記は、`σ` が `K` の正体である場合であるため、`σ m` は `m` になります。

## 両者は同じです

２種類のマップは対応しています。一方向では、`LinMap` のフィールドを `LinearMap` に入れます。反対方向ではそれらを取り出します。 `σ m` は計算により `m` になるため、証明 `T.map_smul` はそのままフィールド `map_smul'` に適合します。

```lean
def toLinearMap (T : LinMap K V W) : V →ₗ[K] W where
  toFun := T
  map_add' := T.map_add
  map_smul' := T.map_smul

def ofLinearMap (T : V →ₗ[K] W) : LinMap K V W where
  toFun := T
  map_add := T.map_add
  map_smul := T.map_smul

def equivLinearMap : LinMap K V W ≃ (V →ₗ[K] W) where
  toFun := toLinearMap
  invFun := ofLinearMap
  left_inv _ := rfl
  right_inv _ := rfl
```

`rfl` の 2 つの証明は、計算により往復すると同じ構造が返されることを示しています。 @fig:fla-two-definitions は 2 つの構造とそれらの間の `Equiv` を示します。 `Equiv` も動作を維持します。 `LinMap` の合成は Mathlib の合成 `∘ₗ` に進み、再び証明は `rfl` になります。

::: figure fig:fla-two-definitions {fig=f4-fla-two-definitions width=1.0}
左: このセクションの構造体 `LinMap K V W` とその 3 つのフィールド。右: Mathlib の構造体 `V →ₗ[K] W`。同じ 3 つのフィールドがあり、そのうち 2 つは親構造体 `AddHom` および `MulActionHom` から取得されます。矢印 `toLinearMap` と `ofLinearMap` はフィールドを移動し、`equivLinearMap` という名前の `Equiv` を形成します。
:::

```lean
example (S : LinMap K W U) (T : LinMap K V W) :
    (S.comp T).toLinearMap = S.toLinearMap ∘ₗ T.toLinearMap := rfl

end LinMap

end F4
```

## どれを使うか

今後、このファイルは `V →ₗ[K] W` で動作します。 `Equiv` は、何も失われていないことを示しています。`LinMap` に関する各ステートメントは、`→ₗ[K]` に移動したり、元に戻ったりすることができます。その代わりに、Mathlib は各 `T : V →ₗ[K] W` に補題 `map_zero`、`map_neg`、`map_sub`、`map_sum` などを与え、戦術 `simp` はそれらを認識します。これは形式化の通常の道です。手動で概念を一度構築して、必要なものを確認し、それがライブラリと一致することを証明してから、ライブラリを使用します。

::: check chk:fla-maps
1. タイプ `LinMap K V W` がフィールドに `K` という名前を付けるのはなぜですか? 2 つの異なるフィールドにわたるベクトル空間であるグループを与えます。
2. `ext` では、`map_add` および `map_smul` フィールドに関する仮説が必要ないのはなぜですか?
3. `V →ₗ[K] W` の `σ` は何ですか? `σ m` は何になりますか?
:::
