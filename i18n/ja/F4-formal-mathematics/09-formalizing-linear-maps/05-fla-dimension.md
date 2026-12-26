---
title: ディメンション
---

階数帰無定理は次元をカウントします。 A1 は、第 5 章で次元を構築します。独立リスト、基底、交換補題、空間のすべての基底が同じ長さであるという定理です。このセクションでは、この章が Mathlib からすべてを取得し、使用される名前を示し、マップのランクと無効を定義する理由を説明します。

## なぜそれを採用するのか

A1 の第 5 章を形式化したものは、それ自体が独立したプロジェクトです。 2 つの塩基が同じ長さであるという中心的な証明には、交換補題、その組み合わせを含むベクトルの有限リスト、および長さの帰納法が必要です。これらはそれぞれ、Lean の数ページです。第 6 章の正式化にはすべての章が必要ですが、そのどれもが線形マップに関するものではありません。 Mathlib には、あらゆる次元のベクトル空間、およびフィールドではないリングに関する理論全体が含まれています。したがって、私たちはそれを使用し、第 6 章に注意を払い続けます。これもセクション 9.1 のルールです。使用するものはそのまま使用します。

その代償として、名前を学ばなければなりません。そのうちの 4 つはこの章を担っています。

- `Module.Basis ι K V` は、タイプ `ι` によってインデックス付けされた `V` のベースのタイプです。基底 `b` は `ι` から `V` までの関数なので、`b i` はベクトルになります。そのフィールド `repr` は、基底内のベクトルの座標を示します。
- `FiniteDimensional K V` は、`V` が有限のスパニング セットを持つことを示すクラスです。
- `Module.finrank K V : ℕ` は、`V` が有限次元の場合は `V` の次元であり、それ以外の場合は `0` です。 @pit:fla-missing-hypothesis はこのジャンク価値の危険性を示しました。
- `Submodule K V` は、セクション 9.3 にあるように、部分空間のタイプです。セクション 8.5 で説明したように、部分空間 `S` はタイプ `↥S` になり、`Module.finrank K S` はその次元になります。

こちらは仕事中の二人です。 `Pi.basisFun K (Fin n)` は `Kⁿ` の標準基礎であり、`Module.finrank_fin_fun` は、`Kⁿ` の寸法が `n` であることを示します。

```lean
open Module

example : finrank ℝ (Fin 3 → ℝ) = 3 := Module.finrank_fin_fun ℝ

example : Pi.basisFun ℝ (Fin 3) 1 = ![0, 1, 0] := by
  ext i
  fin_cases i <;> simp
```

基底のある空間の次元は基底ベクトルの数です。 Mathlib では、これは補題 `Module.finrank_eq_card_basis` であり、定義を適切にする定理とともに A1 の @def:dimension を形式化します。

## ランクと無効

`finrank` では、A1 の 2 つの番号、@def:rank-of-map と @def:nullity がそれぞれ 1 行になります。 Mathlib では計算を行わない基数によって `finrank` が定義されているため、両方とも `noncomputable` です。

```lean
open Module

variable {K V W : Type*} [Field K] [AddCommGroup V] [Module K V]
  [AddCommGroup W] [Module K W]

namespace F4

noncomputable def rankOf (T : V →ₗ[K] W) : ℕ := finrank K (LinearMap.range T)

noncomputable def nullity (T : V →ₗ[K] W) : ℕ := finrank K (LinearMap.ker T)

end F4
```

セクション 9.3 のマップ `T3` の場合、無効は $2$、ランクは $1$ です。

## 基礎の拡張

A1 のランクヌルリティ定理の証明は、カーネルの基底 $\mathbf{k}_1, \dots, \mathbf{k}_q$ から始まり、@thm:basis-exists によって $V$ の基底 $\mathbf{k}_1, \dots, \mathbf{k}_q, \mathbf{v}_1, \dots, \mathbf{v}_r$ まで拡張されます。 Mathlib には、この拡張子が `Module.Basis.extend` としてあり、関数として指定されたリストの場合は `Module.Basis.sumExtend` としてあります。 @fig:fla-basis-extension は `T3` についてそれを示しています。カーネルは $\mathbf{k}_1 = (1, -1, 0)$ および $\mathbf{k}_2 = (0, 0, 1)$ を基底とする平面であり、1 つの新しいベクトル $\mathbf{v}_1 = (1, 0, 0)$ によって $\mathbb{R}^3$ の基底が完成します。

::: figure fig:fla-basis-extension {fig=f4-fla-basis-extension width=0.8}
セクション 9.3 のマップ `T3` の基礎の拡張。カーネルはプレーン $x + y = 0$ で、ベースは $\mathbf{k}_1 = (1, -1, 0)$ および $\mathbf{k}_2 = (0, 0, 1)$ です。新しいベクトル $\mathbf{v}_1 = (1, 0, 0)$ は平面から外れており、3 つのベクトルが $\mathbb{R}^3$ の基礎を形成します。 $\mathbf{v}_1$ がまたがるライン $C$ は、$\mathbf{0}$ でのみ平面と交わっており、平面とラインは一緒に $\mathbb{R}^3$ にまたがります。
:::

新しいベクトルは、図の線である部分空間 $C$ にまたがります。これには 2 つのプロパティがあります。$C$ は $\mathbf{0}$ でのみカーネルと一致し、カーネルと $C$ は合わせて $V$ にまたがります。このような部分空間はカーネルを補うものです。 Lean では、部分空間にはインデックスがないため、ベクトル $\mathbf{v}_j$ を使用するよりも部分空間 $C$ を使用する方が簡単なことがよくあります。 Mathlib では補数の存在を次のように述べています。

```lean
#check @Submodule.exists_isCompl
```

```text
@Submodule.exists_isCompl : ∀ {K : Type u_4} {V : Type u_5} [inst : DivisionRing K] [inst_1 : AddCommGroup V]
  [inst_2 : Module K V] (p : Submodule K V), ∃ q, IsCompl p q
```

命題 `IsCompl p q` は格子理論から来ています。それは、`p ⊓ q = ⊥` と `p ⊔ q = ⊤`: 2 つの部分空間の会合がゼロ部分空間であり、それらの結合が空間全体であると述べています。これらは $C$ の 2 つのプロパティです。 Mathlib は、`p` を `V` に含めることの左逆関数を使用して `Submodule.exists_isCompl` を証明し、基底の拡張によってその左逆関数を構築します。したがって、A1 の証明と次のセクションの証明は同じ事実に基づいています。部分空間と補空間の次元を合計すると、次のようになります。

```lean
#check @Submodule.finrank_add_eq_of_isCompl
```

```text
@Submodule.finrank_add_eq_of_isCompl : ∀ {K : Type u_4} {V : Type u_5} [inst : DivisionRing K] [inst_1 : AddCommGroup V]
  [inst_2 : Module K V] [FiniteDimensional K V] {U W : Submodule K V},
  IsCompl U W → finrank K ↥U + finrank K ↥W = finrank K V
```

これは、A1 の証明のカウント $\dim V = q + r$ です。$V$ の基底には、カーネルの $q$ ベクトルと $C$ の $r$ ベクトルがあります。

どちらの補題も、`Field` ではなく、`DivisionRing` を要求します。ディビジョンリングは法則$ab = ba$のないフィールドです。 Mathlib は、証明に必要な最も弱い仮説を使用して各補題を記述し、フィールドは除算リングであるため、補題は `K` に適用されます。第 4 章では、インスタンス検索がフィールドからディビジョン リングを見つける方法について説明しました。

::: check chk:fla-dimension
1. `Module.finrank ℝ (ℕ → ℝ)` とは何ですか?またその理由は何ですか?
2. $(1, 0, 0)$を通る行以外の`T3`のカーネルを補完してください。
3. `DivisionRing` に関する補題が `Field` にも使用できるのはなぜですか?
:::
