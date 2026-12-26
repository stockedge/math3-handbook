---
title: 行列とマップ
---

A1 は、@thm:matrix-of-map で、各線形マップ $T \colon K^n \to K^m$ が、ちょうど 1 つの $m \times n$ 行列 $A$ (列 $j$ が $T\mathbf{e}_j$ である行列) を乗算したものであることを証明します。このセクションでは、Leanの定理を述べて証明し、その後、合成の行列が行列の積であることを証明します。

## Mathlib の行列

Mathlib では、行列は 2 つのインデックスの関数です。

```lean
#print Matrix
```

```text
def Matrix.{u, u', v} : Type u → Type u' → Type v → Type (max u u' v) :=
fun m n α => m → n → α
```

したがって、`Matrix (Fin m) (Fin n) K` は `Fin m → Fin n → K` 型で、`A i j` は行 `i` と列 `j` のエントリで、インデックスは 0 から始まります。 `Kⁿ` のベクトルは関数 `Fin n → K` です。行列とベクトルの積は `A *ᵥ x` で、そのエントリ `i` は `A i j * x j` の `j` の合計です。表記 `!![1, 2; 3, 4]` は行列を行ごとに書き込み、`![1, 0]` はベクトルを書き込みます。

```lean
open Matrix

#eval !![1, 2; 3, 4] *ᵥ ![1, 0]
#eval !![1, 2; 3, 4] *ᵥ ![0, 1]
```

```text
![1, 3]
![2, 4]
```

2 つの結果は行列の列です。これがセクション全体の考え方です。単位ベクトル $\mathbf{e}_j$ を掛けた行列が列 $j$ になります。 Lean では、単位ベクトル $\mathbf{e}_j$ は `Pi.single j 1` です。これは、`j` では `1`、他の場所では `0` である関数です。

マップ $\mathbf{x} \mapsto A\mathbf{x}$ は線形であり、Mathlib はそれを証明とともに `Matrix.mulVecLin A : (Fin n → K) →ₗ[K] (Fin m → K)` としてパックします。その値は、計算による積です。

```lean
example (A : Matrix (Fin 2) (Fin 3) ℚ) (x : Fin 3 → ℚ) : A.mulVecLin x = A *ᵥ x := rfl
```

## マップのマトリックス

A1 と同様に、線形マップの行列をエントリごとに定義します。エントリ `(i, j)` は、$T\mathbf{e}_j$ の座標 `i` です。

```lean
open Matrix

variable {K : Type*} [Field K] {m n p : ℕ}

namespace F4

def matrixOf (T : (Fin n → K) →ₗ[K] (Fin m → K)) : Matrix (Fin m) (Fin n) K :=
  fun i j => T (Pi.single j 1) i
```

::: theorem thm:fla-matrix-of-map (The matrix of a map, formal) {lean="none: the theorem matrix_of_map of this chapter, below"}
各 `T : (Fin n → K) →ₗ[K] (Fin m → K)`、すべての `x` の `T x = matrixOf T *ᵥ x`、およびすべての `x` の `T x = A *ᵥ x` を含む各行列 `A` は、`matrixOf T` です。 @thm:matrix-of-map を形式化します。
:::

```lean
theorem matrix_of_map (T : (Fin n → K) →ₗ[K] (Fin m → K)) :
    (∀ x, T x = matrixOf T *ᵥ x) ∧
      ∀ A : Matrix (Fin m) (Fin n) K, (∀ x, T x = A *ᵥ x) → A = matrixOf T := by
  constructor
  · intro x
    have hx : x = ∑ j, x j • Pi.single j 1 := by
      ext i
      simp [Finset.sum_apply, Pi.single_apply]
    conv_lhs => rw [hx]
    rw [map_sum]
    ext i
    simp [Matrix.mulVec, dotProduct, matrixOf, Finset.sum_apply, mul_comm]
  · intro A hA
    ext i j
    simp [matrixOf, hA]
```

存在証明はA1の証明です。ベクトル $\mathbf{x}$ は、単位ベクトルの組み合わせ $\sum_j x_j \mathbf{e}_j$、つまり `hx` です。戦術 `conv_lhs => rw [hx]` は、この形式の `x` をゴールの左側にのみ配置します。プレーンな `rw [hx]` は右側の `x` も変更するためです。次に、`map_sum` および `simp` と `map_smul` を組み合わせると、$T\mathbf{x} = \sum_j x_j\, T\mathbf{e}_j$ が得られます。この和の座標 `i` は $\sum_j T(\mathbf{e}_j)_i\, x_j$ となり、`matrixOf T *ᵥ x` の座標 `i` になります。最後の `simp` は、因子の順序が `mul_comm` である `mulVec` と `dotProduct` を展開した後にこれを確認します。

一意性の証明には、`A` のエントリ `(i, j)` が必要です。 `A *ᵥ Pi.single j 1` は `A` の列 `j` であるため、単位ベクトルでの仮説 `hA` は、この列が $T\mathbf{e}_j$ であることを示します。 Mathlib には、`simp` の補題として列に関するこの事実があり、`simp` はそれを見つけます。 @fig:fla-matrix-map は両方の部分を示しています。

::: figure fig:fla-matrix-map {fig=f4-fla-matrix-map width=1.0}
マップ $T(x, y, z) = (x + 2y,\, y + 3z)$ のマトリックス。左: $\mathbb{Q}^3$ の単位ベクトル `Pi.single 0 1`、`Pi.single 1 1`、`Pi.single 2 1`。中央: 行列 `matrixOf T`、その列 $j$ は $T\mathbf{e}_j$ です。右: ベクトル $\mathbf{x}$ は、重み $x_0, x_1, x_2$ を持つ列の組み合わせである $T\mathbf{x}$ に移動します。
:::

`#eval` によるテスト: マトリックスのマップのマトリックスが再びそのマトリックスになります。

```lean
def A0 : Matrix (Fin 2) (Fin 3) ℚ := !![1, 2, 0; 0, 1, 3]

#eval matrixOf A0.mulVecLin
#eval A0 *ᵥ ![1, 1, 1]
```

```text
!![1, 2, 0; 0, 1, 3]
![3, 4]
```

最初の行では、各 $j$ の $T\mathbf{e}_j$ を計算し、結果から行列を構築します。数値は有理数であるため、ここでは `#eval` が機能します。

## 組成物のマトリックス

A1 は、任意のスペースのベースに対して @thm:composition-matrix を証明します。ここでは、$K^n$ の単位ベクトルについてそれを証明し、以下の Mathlib から一般的な形式を取得します。証明では、@thm:fla-matrix-of-map の一意性の部分を使用します。行列がマップの行列であることを示すには、マップの値を与えることを示すだけで十分です。

```lean
theorem matrixOf_comp (S : (Fin m → K) →ₗ[K] (Fin p → K))
    (T : (Fin n → K) →ₗ[K] (Fin m → K)) :
    matrixOf (S ∘ₗ T) = matrixOf S * matrixOf T := by
  symm
  apply (matrix_of_map (S ∘ₗ T)).2
  intro x
  rw [LinearMap.comp_apply, (matrix_of_map T).1 x, (matrix_of_map S).1, Matrix.mulVec_mulVec]

end F4
```

`symm` と `apply` の後の目標は、$S$ と $T$ の行列 $A$ と $B$ を含む $S(T\mathbf{x}) = (AB)\mathbf{x}$ です。書き換えにより、$T\mathbf{x}$ が $B\mathbf{x}$ に置き換えられ、次に $S(B\mathbf{x})$ が $A(B\mathbf{x})$ に置き換えられ、補題 `Matrix.mulVec_mulVec` により $A(B\mathbf{x})$ が $(AB)\mathbf{x}$ に変わります。 A1 は、積の $j$ 列の計算によって同じ事実を証明します。最後の部分の定理が機能するため、ここでの証明にはエントリによる計算は必要ありません。

## Mathlib の形式

Mathlib には、`LinearMap.toMatrix'` という名前の `matrixOf` と、その逆の `Matrix.toLin'` があります。これらは、`Fin n → K` から `Fin m → K` のマップと行列の間に線形等価性を形成します。 `V` の基底 `b` および `W` の `c` の場合、マップ `LinearMap.toMatrix b c` は A1 の行列 @def:matrix-of-map を与え、補題 `LinearMap.toMatrix_comp` は完全に @thm:composition-matrix になります。 @exr:fla-change-of-basisは基底の変更に使用します。

::: check chk:fla-matrices
1. `#eval !![1, 2; 3, 4] *ᵥ ![1, 1]` は何を出力しますか?なぜ 2 つの列の合計なのでしょうか?
2. `matrix_of_map` の証明で `rw [hx]` ではなく `conv_lhs => rw [hx]` が使用されるのはなぜですか?
3. `matrixOf_comp` の証明では積のエントリは計算されません。どの定理がそれに当てはまりますか?
:::
