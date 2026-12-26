---
title: ソリューション
---

## 小切手の答え

::: answer chk:fla-plan
1. チェッカーは、自分の発言を証明しない証拠を見つけます。本が何を意味するのかがわからないので、本と異なる定義や本以外のことを言っている記述を見つけることができません。
2. 2 つの矢印: @cor:injective-iff-surjective から @thm:rank-nullity-maps への矢印と、そこから @prop:kernel-injective への矢印。
3. この定理は、カーネルとイメージの `V` の次元をカウントします。カーネルは `V` の部分空間であり、イメージは `V` のイメージであるため、`V` が持つ場合、両方とも有限の次元を持ちます。 A1 が定理の後に述べているように、空間 `W` は何の役割も果たしておらず、無限の次元を持つことができます。
:::

::: answer chk:fla-maps
1. 関数 `toFun : V → W` には `K` が記載されていません。 `map_smul` の法則だけがそうします。同じグループを複数のフィールドにわたるベクトル空間にすることができます。たとえば、`ℂ` は、`ℂ` および `ℝ` 上のベクトル空間です。マップは `ℝ` 上では線形になりますが、複素共役のように `ℂ` 上では線形になりません。
2. フィールド `map_add` および `map_smul` は証明です。同じ命題の 2 つの証明は証明の無関係性によって等しいため、`congr` は助けなしにこれらの方程式を閉じます。
3. `σ` は、`V` のスカラーから `W` のスカラーへのリング マップです。 `V →ₗ[K] W` では `RingHom.id K` となり、`σ m` は `m` になります。
:::

::: answer chk:fla-kernel-image
1. `LinearMap.ker T` は、`kernel T` と同じセットであるキャリア `{v | T v = 0}` で定義されているため、2 つの構造は計算により一致します。 `LinearMap.range T` は、キャリアがセット `{w | ∃ v, v ∈ ⊤ ∧ T v = w}` である `T` の下に `⊤` のイメージとして構築されます。 `image T` と同じメンバーですが、用語が異なるため、証明はメンバーを比較します。
2. ベクトル `![1, 0, 0]`。 $(x, y, z)$ と $x + y = 1$ の各ベクトルは機能します (例: `![0, 1, 7]`)。
3. Mathlib の補題 `map_sub`。セクション 9.2 の `LinMap.map_sub` を置き換えます。
:::

::: answer chk:fla-matrices
1. `![3, 7]` と出力されます。ベクトル `![1, 1]` は $\mathbf{e}_0 + \mathbf{e}_1$ で、単位ベクトルとの積は列であるため、結果は 2 つの列 $(1, 3)$ と $(2, 4)$ の合計になります。
2. プレーン `rw [hx]` は、ゴール内の各 `x` を置き換えます。また、右側の `matrixOf T *ᵥ x` 内の `x` も置き換えます。すると右側も長い和になり、最後の`simp`は`matrixOf T *ᵥ x`の座標が見えなくなります。 `conv_lhs` は書き換えを左側に制限します。
3. `matrix_of_map`のユニークな部分。これにより、ベクトル上のマップの値への要求が削減され、残りは `Matrix.mulVec_mulVec` が実行します。
:::

::: answer chk:fla-dimension
1. `0`です。空間 `ℕ → ℝ` は無限の次元を持ち、`finrank` はそのような空間に対してジャンク値 `0` を与えます。
2. 平面 $x + y = 0$ 内にない $\mathbf{0}$ を通る各ライン。たとえば、$(0, 1, 0)$ または $(1, 1, 1)$ を通るライン。
3. 各フィールドは分割リングです。 Mathlib には、`Field K` から `DivisionRing K` を与えるインスタンスがあり、補題が除算リングを要求したときにインスタンス検索でそれが見つかります。
:::

::: answer chk:fla-rank-nullity
1. ステップ `hspan : C.map T = LinearMap.range T`。
2. 部分空間上の順序 `≤` は包含であるため、目標は `∀ w, w ∈ LinearMap.range T → w ∈ C.map T` に展開されます。戦術 `rintro` は `w` と `∃ v, T v = w` の証明を導入し、パターン `⟨v, rfl⟩` は証明を分解して `w` を `T v` に置き換えます。
3. それは方程式 `hdim` と `hCdim` を知っています。ここで、`finrank K C` はもう 1 つの未知の数です。目標は、`omega` が行う線形演算による 2 つの方程式から導き出されます。
:::

::: answer chk:fla-corollaries
1. `V ≃ₗ[K] W` 型はデータです。その項は線形等価です。ステートメントは命題である必要があり、`Nonempty (V ≃ₗ[K] W)` は型に項があるという命題です。
2. `Module.finBasis K W` は `Fin (finrank K W)` によってインデックス付けされており、`Module.Basis.constr` には、`V` の基底と同じタイプ (`Fin (finrank K V)`) によってインデックス付けされた `W` のベクトルが必要です。これら 2 つのタイプは、計算ではなく、仮説 `hd` によってのみ等しいため、証明では正しいインデックス タイプを持つ `W` の基底を Mathlib に要求します。
3. セクション 9.3 の部分。A1 の約 1300 ワードに相当する 67 行。 Mathlib が提供するもの、つまりセットとしてのカーネルとイメージ、それらが部分空間であることの証明、そして同じセットを再び Mathlib の部分空間として構築するものを手動で構築します。 A1 では、これらの定義と証明に数行しか必要としません。
:::

## ソリューション

::: solution exr:fla-state-five
すべてのソリューションの無駄のないコードが 1 つのファイルを形成します。それは共通変数から始まり、セクション 9.2 の定義 `LinMap` とその強制法から始まります。

```lean
open Module Matrix

variable {K V W U : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W] [AddCommGroup U] [Module K U]

namespace F4.Sol

structure LinMap (K V W : Type*) [Field K] [AddCommGroup V] [Module K V]
    [AddCommGroup W] [Module K W] where
  toFun : V → W
  map_add : ∀ u v, toFun (u + v) = toFun u + toFun v
  map_smul : ∀ (c : K) (v : V), toFun (c • v) = c • toFun v

instance : CoeFun (LinMap K V W) (fun _ => V → W) := ⟨LinMap.toFun⟩
```

各ステートメントは、`Prop` タイプの定義です。 Lean はその型と名前をチェックし、`#check` はそれが命題であることを示します。

```lean
section
variable (K V W)

def FibersStatement : Prop :=
  ∀ (T : V →ₗ[K] W) (v₀ v : V) (w : W), T v₀ = w → (T v = w ↔ v - v₀ ∈ LinearMap.ker T)

def DimensionBoundStatement : Prop :=
  FiniteDimensional K V → FiniteDimensional K W →
    ∀ T : V →ₗ[K] W, Function.Injective T → finrank K V ≤ finrank K W

def MapFromBasisStatement : Prop :=
  ∀ (n : ℕ) (b : Module.Basis (Fin n) K V) (w : Fin n → W),
    ∃! T : V →ₗ[K] W, ∀ i, T (b i) = w i

def InverseLinearStatement : Prop :=
  ∀ T : V →ₗ[K] W, Function.Bijective T →
    ∃ S : W →ₗ[K] V, (∀ w, T (S w) = w) ∧ ∀ v, S (T v) = v

def SimilarTraceStatement : Prop :=
  ∀ (n : ℕ) (A P : Matrix (Fin n) (Fin n) K), IsUnit P → (P⁻¹ * A * P).trace = A.trace

end

#check FibersStatement
```

```text
F4.Sol.FibersStatement.{u_1, u_2, u_3} (K : Type u_1) (V : Type u_2) (W : Type u_3) [Field K] [AddCommGroup V]
  [Module K V] [AddCommGroup W] [Module K W] : Prop
```

(b) では、`Prop` 型の定義は `:=` の後のインスタンス引数を取ることができないため、有限次元の仮説が含意の前提として表示されます。別の方法は、それらを `variable` 行に置くことです。
:::

::: solution exr:fla-read-statement
@cor:injective-iff-surjective の後半、つまり演算子の場合を形式化しようとします。仮説 `[FiniteDimensional K V]` がありません。すべてのシーケンスの空間 `ℕ → K` 上で、右シフト `fun f n => if n = 0 then 0 else f (n - 1)` は線形かつ単射的です。各値には `n = 0` にエントリ `0` があるため、これは全射的ではありません。 A1 は当然の結果としてこの例を示します。
:::

::: solution exr:fla-eval-matrix
```lean
#eval !![1, 2; 3, 4] *ᵥ ![2, -1]
#eval (!![1, 2; 3, 4] * !![0, 1; 1, 0] : Matrix (Fin 2) (Fin 2) ℚ)
#eval (Matrix.mulVecLin !![1, 2; 3, 4] : (Fin 2 → ℚ) →ₗ[ℚ] (Fin 2 → ℚ)) ![2, 5]
```

```text
![0, 2]
!![2, 1; 4, 3]
![12, 26]
```

1 つ目は、$2$ 倍の最初の列から 2 番目の列を引いたものです。 2 つの座標を交換する行列の積は、2 つの列を交換します。最後は$2 (1, 3) + 5 (2, 4)$です。
:::

::: solution exr:fla-ker-member
```lean
example : ![2, 1, -1] ∈ LinearMap.ker (Matrix.mulVecLin !![(1 : ℚ), -1, 1; 0, 1, 1]) := by
  rw [LinearMap.mem_ker]
  ext i
  fin_cases i <;> norm_num

example : ![1, 0] ∈ LinearMap.range (Matrix.mulVecLin !![(1 : ℚ), -1, 1; 0, 1, 1]) :=
  ⟨![1, 0, 0], by
    ext i
    fin_cases i <;> simp⟩
```

ベクトル `![1, 0]` は最初の列であるため、`![1, 0, 0]` がそこに送信されます。
:::

::: solution exr:fla-linear-map-rules
```lean
theorem LinMap.map_zero (T : LinMap K V W) : T 0 = 0 := by
  have h := T.map_smul 0 0
  rwa [zero_smul, zero_smul] at h

theorem LinMap.map_finsum (T : LinMap K V W) {ι : Type*} (s : Finset ι) (f : ι → V) :
    T (∑ i ∈ s, f i) = ∑ i ∈ s, T (f i) := by
  classical
  induction s using Finset.induction_on with
  | empty => simpa using T.map_zero
  | insert a s ha ih => rw [Finset.sum_insert ha, Finset.sum_insert ha, T.map_add, ih]

theorem LinMap.map_combination (T : LinMap K V W) {n : ℕ} (c : Fin n → K) (v : Fin n → V) :
    T (∑ i, c i • v i) = ∑ i, c i • T (v i) := by
  rw [T.map_finsum]
  simp only [T.map_smul]
```

フィンセットの誘導には 2 つのケースがあります。空のフィンセットの場合、両側は `T 0` と `0` です。 `insert a s` と `a ∉ s` の場合、両方の合計が `a` で項を分割し、帰納法仮説を使用した `map_add` が残りを処理します。
:::

::: solution exr:fla-projection-kernel
```lean
def proj : LinMap K (K × K) (K × K) where
  toFun p := (p.1, 0)
  map_add p q := by simp
  map_smul c p := by simp

example : {p | proj (K := K) p = 0} = {p | p.1 = 0} := by
  ext p
  show (p.1, (0 : K)) = 0 ↔ p.1 = 0
  simp [Prod.ext_iff]

example : {w | ∃ p, proj (K := K) p = w} = {p | p.2 = 0} := by
  ext w
  constructor
  · rintro ⟨p, rfl⟩
    exact rfl
  · intro hw
    have hw' : w.2 = 0 := hw
    exact ⟨w, Prod.ext rfl hw'.symm⟩
```

引数 `(K := K)` はフィールドに名前を付けますが、Lean はそれ自体ではセットから見つけることができません。
:::

::: solution exr:fla-rotation
```lean
def ofMatrix {m n : ℕ} (A : Matrix (Fin m) (Fin n) K) : LinMap K (Fin n → K) (Fin m → K) where
  toFun x := A *ᵥ x
  map_add x y := Matrix.mulVec_add A x y
  map_smul c x := Matrix.mulVec_smul A c x

noncomputable def rot (θ : ℝ) : LinMap ℝ (Fin 2 → ℝ) (Fin 2 → ℝ) :=
  ofMatrix !![Real.cos θ, -Real.sin θ; Real.sin θ, Real.cos θ]

example (θ : ℝ) : rot θ ![1, 0] = ![Real.cos θ, Real.sin θ] := by
  ext i
  fin_cases i <;> simp [rot, ofMatrix]

example (θ φ : ℝ) (x : Fin 2 → ℝ) : rot θ (rot φ x) = rot (θ + φ) x := by
  ext i
  fin_cases i <;> simp [rot, ofMatrix, Real.cos_add, Real.sin_add] <;> ring
```

加算式で`simp`をすると、各座標は$\cos\theta$、$\sin\theta$、$\cos\varphi$、$\sin\varphi$と$\mathbf{x}$の座標の多項式の方程式となり、`ring`で証明されます。
:::

::: solution exr:fla-zero-map
```lean
def zeroMap : LinMap K V W where
  toFun _ := 0
  map_add _ _ := by simp
  map_smul _ _ := by simp

example : {v | (zeroMap : LinMap K V W) v = 0} = Set.univ := by
  ext v
  simp only [Set.mem_univ, iff_true]
  exact rfl

example : {w | ∃ v, (zeroMap : LinMap K V W) v = w} = {0} := by
  ext w
  simp only [Set.mem_singleton_iff]
  constructor
  · rintro ⟨v, rfl⟩
    exact rfl
  · rintro rfl
    exact ⟨0, rfl⟩
```

@ex:kernel-image のパート 4 には両方の事実が記載されています。画像は零部分空間なのでランクは$0$、カーネルは全て$V$なので無効は$\dim V$となります。階数帰無定理は $\dim V = \dim V + 0$ になります。
:::

::: solution exr:fla-equiv-id
```lean
def LinMap.id : LinMap K V V where
  toFun v := v
  map_add _ _ := rfl
  map_smul _ _ := rfl

def LinMap.comp (S : LinMap K W U) (T : LinMap K V W) : LinMap K V U where
  toFun v := S (T v)
  map_add u v := by rw [T.map_add, S.map_add]
  map_smul c v := by rw [T.map_smul, S.map_smul]

def LinMap.toLinearMap (T : LinMap K V W) : V →ₗ[K] W where
  toFun := T
  map_add' := T.map_add
  map_smul' := T.map_smul

def LinMap.ofLinearMap (T : V →ₗ[K] W) : LinMap K V W where
  toFun := T
  map_add := T.map_add
  map_smul := T.map_smul

example : (LinMap.id : LinMap K V V).toLinearMap = LinearMap.id := rfl

example (S : W →ₗ[K] U) (T : V →ₗ[K] W) :
    LinMap.ofLinearMap (S ∘ₗ T) = (LinMap.ofLinearMap S).comp (LinMap.ofLinearMap T) := rfl
```

両側は、同じ関数 (`fun v => v` または `fun v => S (T v)`) と証明から構築された構造です。関数は定義を展開することによって一致し、証明は証明の無関連性によって一致します。これはカーネルが定義上の同等性のチェックに使用します。
:::

::: solution exr:fla-dimension-bounds
```lean
theorem rank_nullity [FiniteDimensional K V] (T : V →ₗ[K] W) :
    finrank K V = finrank K (LinearMap.ker T) + finrank K (LinearMap.range T) := by
  have h1 := Submodule.finrank_quotient_add_finrank (LinearMap.ker T)
  have h2 := LinearEquiv.finrank_eq (LinearMap.quotKerEquivRange T)
  omega

theorem le_of_injective [FiniteDimensional K V] [FiniteDimensional K W] (T : V →ₗ[K] W)
    (h : Function.Injective T) : finrank K V ≤ finrank K W := by
  have h1 := rank_nullity T
  have h2 := Submodule.finrank_le (LinearMap.range T)
  rw [LinearMap.ker_eq_bot.mpr h, finrank_bot] at h1
  omega

theorem le_of_surjective [FiniteDimensional K V] (T : V →ₗ[K] W)
    (h : Function.Surjective T) : finrank K W ≤ finrank K V := by
  have h1 := rank_nullity T
  rw [LinearMap.range_eq_top.mpr h, finrank_top] at h1
  omega
```

単射マップの場合、カーネルは `⊥`、次元 $0$、つまり $\dim V = \dim \operatorname{im} T \le \dim W$ です。全射マップの場合、イメージは `⊤`、次元 $\dim W$、つまり $\dim V = \dim \ker T + \dim W$ です。後半には、`W` の有限次元は必要ありません。式から導かれます。
:::

::: solution exr:fla-map-from-basis
```lean
theorem map_from_basis {n : ℕ} (b : Module.Basis (Fin n) K V) (w : Fin n → W) :
    ∃! T : V →ₗ[K] W, ∀ i, T (b i) = w i := by
  refine ⟨b.constr K w, fun i => b.constr_basis K w i, ?_⟩
  intro S hS
  apply b.ext
  intro i
  rw [hS, b.constr_basis]
```

`b.constr K w` は A1 のマップです。$\sum c_i \mathbf{b}_i$ を $\sum c_i \mathbf{w}_i$ に送信します。一意性については、`Module.Basis.ext` は、基底で一致する 2 つの線形マップは等しいと述べています。
:::

::: solution exr:fla-matrix-rank-nullity
`#print Matrix.rank` は、`A.rank` が `finrank R ↥A.mulVecLin.range` (列空間の次元) であることを示します。

```lean
theorem matrix_rank_nullity {m n : ℕ} (A : Matrix (Fin m) (Fin n) K) :
    A.rank + finrank K (LinearMap.ker A.mulVecLin) = n := by
  rw [Matrix.rank, LinearMap.finrank_range_add_finrank_ker, Module.finrank_fin_fun]
```

これは、未知数 $n$ を含むシステム $A\mathbf{x} = \mathbf{0}$ の第 2 章、A1 のカウントです。ランクに自由変数の数を加えたものは $n$ であり、自由変数はヌル空間の基礎を与えます。
:::

::: solution exr:fla-nonzero-kernel
```lean
theorem exists_ne_zero_of_lt [FiniteDimensional K V] [FiniteDimensional K W]
    (T : V →ₗ[K] W) (h : finrank K W < finrank K V) : ∃ v, v ≠ 0 ∧ T v = 0 := by
  have h1 := rank_nullity T
  have h2 := Submodule.finrank_le (LinearMap.range T)
  have h3 : LinearMap.ker T ≠ ⊥ := by
    intro hk
    rw [hk, finrank_bot] at h1
    omega
  obtain ⟨v, hv, hne⟩ := Submodule.exists_mem_ne_zero_of_ne_bot h3
  exact ⟨v, hne, hv⟩
```

$m$ 行と $n > m$ 列を持つ行列の場合、`Kⁿ` から `Kᵐ` までの `T = A.mulVecLin` を取得します。この場合、システム $A\mathbf{x} = \mathbf{0}$ にはソリューション $\mathbf{x} \neq \mathbf{0}$ があります。
:::

::: solution exr:fla-inverse-linear
```lean
noncomputable def LinMap.inverse (T : LinMap K V W) (h : Function.Bijective T) :
    LinMap K W V where
  toFun := Function.surjInv h.2
  map_add u w := by
    apply h.1
    rw [T.map_add]
    simp only [Function.surjInv_eq h.2]
  map_smul c w := by
    apply h.1
    rw [T.map_smul]
    simp only [Function.surjInv_eq h.2]
```

`Function.surjInv h.2` は、`w` ごとに、選択した公理を使用して `T` が `w` に送信するベクトルを選択するため、定義は `noncomputable` になります。 `V` のベクトルの方程式を証明するには、`apply h.1` は `T` の後に同じ方程式を求めます。そこでは、選択したベクトルの `map_add` とプロパティ `Function.surjInv_eq` により、両側が `u + w` になります。これがA1の証明です。
:::

::: solution exr:fla-change-of-basis
```lean
theorem change_of_basis {n : ℕ} (b b' : Module.Basis (Fin n) K V) (T : V →ₗ[K] V) :
    LinearMap.toMatrix b' b' T =
      (b.toMatrix b')⁻¹ * LinearMap.toMatrix b b T * b.toMatrix b' := by
  have hinv : (b.toMatrix b')⁻¹ = b'.toMatrix b :=
    Matrix.inv_eq_left_inv (b'.toMatrix_mul_toMatrix_flip b)
  rw [hinv, basis_toMatrix_mul_linearMap_toMatrix_mul_basis_toMatrix]
```

行列 `b.toMatrix b'` は、列 `j` として、A1 の行列 $P$ である `b` 内の `b' j` の座標を持ちます。 2 つの積が `Module.Basis.toMatrix_mul_toMatrix_flip` による恒等式であるため、その逆行列は `b'.toMatrix b` になります。補題 `basis_toMatrix_mul_linearMap_toMatrix_mul_basis_toMatrix` は、それぞれ 2 つの塩基を持つ 2 つの空間間のマップの基底の変更であり、今回のケースは 4 つの塩基すべてが `V` に存在するケースです。 `rw?` または `LinearMap.toMatrix, Module.Basis.toMatrix` を使用した Loogle で検索すると見つかります。
:::

::: solution exr:fla-section-six
A1 では、同型写像は全単射線形写像です。 Lean ではそれを述語として記述し、逆はマップをその逆でパックする `LinearEquiv.ofBijective` から来ます。

```lean
def IsIsomorphism (T : V →ₗ[K] W) : Prop := Function.Bijective T

noncomputable def inverseOf (T : V →ₗ[K] W) (h : IsIsomorphism T) : W →ₗ[K] V :=
  (LinearEquiv.ofBijective T h).symm.toLinearMap

example (T : V →ₗ[K] W) (h : IsIsomorphism T) (w : W) : T (inverseOf T h w) = w :=
  (LinearEquiv.ofBijective T h).apply_symm_apply w

theorem isomorphic_iff_finrank [FiniteDimensional K V] [FiniteDimensional K W] :
    Nonempty (V ≃ₗ[K] W) ↔ finrank K V = finrank K W :=
  FiniteDimensional.nonempty_linearEquiv_iff_finrank_eq

theorem invertible_matrix {n : ℕ} (A : Matrix (Fin n) (Fin n) K) :
    (Function.Injective A.mulVecLin ↔ Function.Surjective A.mulVecLin) ∧
      (Function.Injective A.mulVec ↔ IsUnit A) ∧ (IsUnit A ↔ IsUnit A.det) :=
  ⟨LinearMap.injective_iff_surjective_of_finrank_eq_finrank rfl,
    Matrix.mulVec_injective_iff_isUnit, Matrix.isUnit_iff_isUnit_det A⟩

end F4.Sol
```

セクション 9.7 は @thm:isomorphic-iff-dimension を手動で証明します。 Mathlib では、強いランク条件を持つリング上の有限ランクの無料モジュールとして、`FiniteDimensional.nonempty_linearEquiv_iff_finrank_eq` として使用されています。 @thm:invertible-matrix の単射写像と全射写像に関する部分は、分割リングの `LinearMap.injective_iff_surjective_of_finrank_eq_finrank` であり、証明 `rfl` は、両側が `finrank K (Fin n → K)` であるため、等しい次元を与えます。 Mathlib では、行列の可逆性を `IsUnit A` と表現します。 A1 の定理の他の記述は `Matrix.mulVec_injective_iff_isUnit` と `Matrix.isUnit_iff_isUnit_det` から来ており、行列式は A1 の第 7 章にのみ記述されています。 Mathlib では、これらの事実のほとんどが、体だけでなく可換環について、および `Fin n` の代わりに任意の有限タイプのインデックスを使って記述されています。
:::
