---
title: 演習
---

この本のピンにあるように、すべての演習では Lean with Mathlib を使用します。演習で `LinMap` を使用する場合は、その定義をセクション 9.2 からファイルにコピーします。

::: exercise exr:fla-state-five {level=1 lean=true}
証明なしで、タイプ `Prop` の定義として 5 つの形式的なステートメントを作成し、それぞれを `#check` でチェックします。 (a) @prop:fibers: $T\mathbf{v}_0 = \mathbf{w}$ の場合、$\mathbf{v} - \mathbf{v}_0$ がカーネル内にあるときは正確に $T\mathbf{v} = \mathbf{w}$。 (b) @cor:dimension-bounds の前半。 (c) @prop:map-from-basis、`Fin n` によってインデックス付けされたベーシスの場合。 (d) @prop:inverse-linear。 (e) @prop:similar-trace、トレースのみ。変数 `K`、`V`、および `W` を明示的に指定して `def Name : Prop := ...` を使用します。
:::

::: exercise exr:fla-read-statement {level=1 lean=true}
以下のLeanテキストは、A1 のどのステートメントを形式化しようとしていますか?それは誤りです。どの仮説が欠落していますか?その仮説がなければそれが偽であることを示す地図を与えてください。

```text
theorem claim (T : V →ₗ[K] V) (h : Function.Injective T) : Function.Surjective T
```
:::

::: exercise exr:fla-eval-matrix {level=1 lean=true}
各行に何が出力されるか推測してください。次に、その上の `open Matrix` で実行し、比較します。

```text
#eval !![1, 2; 3, 4] *ᵥ ![2, -1]
#eval (!![1, 2; 3, 4] * !![0, 1; 1, 0] : Matrix (Fin 2) (Fin 2) ℚ)
#eval (Matrix.mulVecLin !![1, 2; 3, 4] : (Fin 2 → ℚ) →ₗ[ℚ] (Fin 2 → ℚ)) ![2, 5]
```
:::

::: exercise exr:fla-ker-member {level=1 lean=true}
`M : (Fin 3 → ℚ) →ₗ[ℚ] (Fin 2 → ℚ)` を `Matrix.mulVecLin !![1, -1, 1; 0, 1, 1]` とします。セクション 9.3 のように、`![2, 1, -1] ∈ LinearMap.ker M` と `![1, 0] ∈ LinearMap.range M` を証明します。
:::

::: exercise exr:fla-linear-map-rules {level=2 lean=true}
`LinMap` に対する @prop:linear-map-rules の線形結合の法則を証明します。まず、`map_add` と `map_zero` のみを使用して、`Finset.induction_on` を使用した `s` の帰納法によって、フィンセット `s` の `T (∑ i ∈ s, f i) = ∑ i ∈ s, T (f i)` を証明します。次に、`c : Fin n → K` と `v : Fin n → V` について `T (∑ i, c i • v i) = ∑ i, c i • T (v i)` を証明します。
:::

::: exercise exr:fla-projection-kernel {level=2 lean=true}
`proj (x, y) = (x, 0)` で投影 `proj : LinMap K (K × K) (K × K)` を定義します。 `{v | proj v = 0}` という意味でのカーネルが `{p | p.1 = 0}` であり、そのイメージが `{p | p.2 = 0}` であることを証明します。
:::

::: exercise exr:fla-rotation {level=2 lean=true}
値 `A *ᵥ x` を使用して、行列 `A` の `ofMatrix A : LinMap K (Fin n → K) (Fin m → K)` を定義します。次に、行 $(\cos\theta, -\sin\theta)$ と $(\sin\theta, \cos\theta)$ を含む行列によって平面の回転 `rot θ` を定義します。 `rot θ` が `![1, 0]` を `![Real.cos θ, Real.sin θ]` に送信し、`rot θ (rot φ x) = rot (θ + φ) x` を送信することを証明します。
:::

::: exercise exr:fla-zero-map {level=2 lean=true}
ゼロ マップを `LinMap K V W` として定義します。カーネルが `Set.univ` で、イメージが `{0}` であることを証明します。 A1 のどの例がこれら 2 つの事実を述べていますか?彼らは階数帰無定理で何を与えますか?
:::

::: exercise exr:fla-equiv-id {level=2 lean=true}
セクション9.2の`toLinearMap`は`LinMap.id`を`LinearMap.id`に送信し、`ofLinearMap`は`S ∘ₗ T`を`(ofLinearMap S).comp (ofLinearMap T)`に送信することを証明します。 `rfl` が両方を証明する理由を説明してください。
:::

::: exercise exr:fla-dimension-bounds {level=3 lean=true}
単射写像と全射写像に関する Mathlib の補題を使わずに、セクション 9.6 の階数帰無定理から @cor:dimension-bounds の両方の半分を証明します。 `T` が単射写像の場合、`finrank K V ≤ finrank K W`。 `T` が全射法の場合、`finrank K W ≤ finrank K V`。
:::

::: exercise exr:fla-map-from-basis {level=3 lean=true}
@prop:map-from-basis を証明します。基底 `b : Module.Basis (Fin n) K V` とベクトル `w : Fin n → W` の場合、各 `i` に対して `T (b i) = w i` を持つ `T : V →ₗ[K] W` が 1 つだけ存在します。 `Module.Basis.constr`、`Module.Basis.constr_basis`、`Module.Basis.ext`を使用してください。
:::

::: exercise exr:fla-matrix-rank-nullity {level=3 lean=true}
行列 `A : Matrix (Fin m) (Fin n) K` の場合、`A.rank + finrank K (LinearMap.ker A.mulVecLin) = n` を証明します。まず `#print` で `Matrix.rank` の定義を調べます。これはA1第2章のどの定理ですか?
:::

::: exercise exr:fla-nonzero-kernel {level=3 lean=true}
証明: `finrank K W < finrank K V` の場合、各 `T : V →ₗ[K] W` はベクトル `v ≠ 0` を `0` に送信します。階数帰無定理と `Submodule.exists_mem_ne_zero_of_ne_bot` を使用します。これは、方程式よりも未知数の多い均質系について何を示しているのでしょうか?
:::

::: exercise exr:fla-inverse-linear {level=3 lean=true}
`LinMap` の @prop:inverse-linear を証明します。`T : LinMap K V W` および `h : Function.Bijective T` の場合は、`toFun := Function.surjInv h.2` を使用して `inverse T h : LinMap K W V` を構築します。単射 `h.1` を適用して両方の法則を証明します。
:::

::: exercise exr:fla-change-of-basis {level=4 source=axler2024 lean=true}
@thm:change-of-basisを正式化します。 `Fin n` でインデックス付けされた `V` の 2 つの基数 `b` と `b'`、および演算子 `T : V →ₗ[K] V` の場合、`A` を `b` の `T` の行列とし、`P = b.toMatrix b'` とします。 `b'` の `T` の行列が `P⁻¹ A P` であることを証明します。 `T` の行列には `LinearMap.toMatrix` を使用します。第 6 章の検索で必要な補題を見つけます。
:::

::: exercise exr:fla-section-six {level=4 source=mathlib2020 lean=true}
A1、セクション 6.6 の完全版を形式化します: @def:isomorphism、@prop:inverse-linear、@thm:isomorphic-iff-dimension、および A1 が @cor:injective-iff-surjective で証明する @thm:invertible-matrix の一部。次に、Mathlib 内の各ステートメントの形式を見つけて、名前、仮説、一般性など、自分のステートメントと比較します。
:::
