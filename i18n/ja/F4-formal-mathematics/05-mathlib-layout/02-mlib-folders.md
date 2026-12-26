---
title: フォルダー
---

Mathlib の各ファイルはモジュールであり、モジュールの名前はドット付きのファイルのパスです。ファイル `Mathlib/LinearAlgebra/Matrix/ToLin.lean` はモジュール `Mathlib.LinearAlgebra.Matrix.ToLin` です。ファイルは 33 の最上位フォルダーにあります。このセクションは大規模なもののツアーです。小さいものの 1 つは `Basic` と呼ばれるもので、52 個のファイルがあります。 README によれば、すべての領域で使用され、インポートをほとんど必要としないオブジェクトが保持されています。例としては、空ではない、有限および可算型、初等論理、および代数と順序を伴う実数と複素数があります。

## 上位のフォルダー

この表には、ファイル数ごとに上位 12 個の最大フォルダーが示されており、ピンの位置にその行が示されています。セクション 5.3 のプログラムはそれらをカウントしました。

|フォルダー |ファイル |ライン |内容 |
| ------------------ | -----: | -------: | ------------------------------------------------------------ |
| `Algebra` | 1400 | 337 163 |群、環、体、モジュール、順序代数、和と積 |
| `CategoryTheory` | 1140 | 278 033 |カテゴリ、ファ​​ンクター、極限、アーベル圏 |
| `Analysis` | 817 | 256 242 |ノルム空間、導関数、特殊関数、内積空間 |
| `RingTheory` | 735 | 193 835 |イデアル、環上の多項式、局所化、ネーター環 |
| `Topology` | 707 | 201 318 |位相空間、計量空間、コンパクト性、連続性 |
| `Data` | 663 | 143 584 |数値、リスト、有限集合、行列、多項式 |
| `Tactic` | 420 | 84 922 | `ring`、`linarith`、`positivity`などのMathlibの戦術 |
| `LinearAlgebra` | 391 | 115 088 |スパン、ベース、次元、マップとしての行列、固有値 |
| `MeasureTheory` | 342 | 124 287 |メジャー、積分、$L^p$ スペース |
| `Order` | 335 | 101 344 |半次数、格子、フィルター |
| `NumberTheory` | 254 | 79 557 |素数、合同、算術関数、$p$ 進数 |
| `Combinatorics` | 192 | 60 298 |グラフ、集合の有限集合、加法的組み合わせ論 |

`Data` は基本タイプを保持します。自然数の場合は `Data/Nat`、リストの場合は `Data/List`、エントリの配列としての行列の場合は `Data/Matrix` です。構造の理論は、その主題のフォルダーの中に存在します。行列の定義は `Data/Matrix` にあり、行列式は `LinearAlgebra/Matrix/Determinant` にあります。 `Tactic` は定理ではなくプログラムを保持します。第 7 章の各戦術にはそこにファイルがあります。

F1 のコンテンツはいくつかのフォルダーに分散されています。基本ロジックは `Basic/Logic` および `Logic` にあり、セットは `Data/Set` にあり、数値体系は `Data/Nat`、`Data/Int`、`Data/Rat`、および `Basic/Real` にあります。全単射は `Logic/Equiv`、関係と順序は `Order`、基数は `SetTheory/Cardinal`、合同式は `Data/ZMod` と `NumberTheory` にあります。 @fig:mlib-a1-map が示すように、A1 の内容は主に 2 か所にあります。 Mathlib は内積を解析の一部として扱うため、代数は `LinearAlgebra` にあり、長さと角度に関する章は `Analysis/InnerProductSpace` にあります。配列としての行列は `Data/Matrix` にあり、線形微分方程式は `Analysis/ODE` にあります。

::: figure fig:mlib-a1-map {fig=f4-mlib-a1-map width=0.8}
左側の A1 の章は、その内容を保持する Mathlib のフォルダーに結合されています。 6章は`LinearAlgebra/Matrix`のファイルを使用します。ベクトルに関する章と直交性から SVD までの章は `Analysis/InnerProductSpace` (色付きの線) に進みます。 Mathlib には主成分分析用のフォルダーがありません。
:::

## 名前のモジュール

Lean では、環境は各宣言のモジュールを認識します。この関数はそれを要求します:

```lean
open Lean in
/-- The module that declares the constant `n`. -/
def F4.moduleOf (n : Name) : CoreM Name := do
  let env ← getEnv
  let some i := env.getModuleIdxFor? n | throwError "{n} is not imported"
  return env.header.moduleNames[i.toNat]!

#eval F4.moduleOf ``Nat.Prime
#eval F4.moduleOf ``Module.finrank
#eval F4.moduleOf ``LinearMap.ker
#eval F4.moduleOf ``LinearMap.finrank_range_add_finrank_ker
#eval F4.moduleOf ``Real
#eval F4.moduleOf ``Real.pi
#eval F4.moduleOf ``Nat.succ_le_iff
#eval F4.moduleOf ``Function.Injective
```

```text
`Mathlib.Data.Nat.Prime.Defs
`Mathlib.LinearAlgebra.Dimension.Finrank
`Mathlib.Algebra.Module.Submodule.Ker
`Mathlib.LinearAlgebra.FiniteDimensional.Lemmas
`Mathlib.Basic.Real.Basic
`Mathlib.Analysis.SpecialFunctions.Trigonometric.Basic
`Init.Data.Nat.Basic
`Init.Data.Function
```

``` ``Nat.Prime ``` makes a name and checks that a declaration of that name exists. The output shows three things. First, the rank-nullity theorem in the form of A1 is in `FiniteDimensional/Lemmas`, a file of further results, not in a file called rank nullity. Second, the type `Real` is in `Basic/Real`, but the number $\pi$ is defined in the folder of special functions, since Mathlib defines it from the cosine. Third, some names come from Lean itself, in modules that start with `Init` の二重逆引用符: Lean には自然数と関数の独自の小さなライブラリがあり、Mathlib はその上に構築されます。

モジュールの名前は、多くの場合、`Defs`、`Basic`、または `Lemmas` で終わります。ファイル `Defs` には、見出し語とインポートがほとんどない定義が保持されます。ファイル `Basic` には最初のファクトが含まれます。フォルダー内の他のファイルには理論が含まれています。セクション 5.3 で説明しているように、この分割により定義のインポートが安価に保たれます。

::: check chk:mlib-folders
1. 連続関数の定義はどの最上位フォルダーにあると思いますか?派生品？素数？
2. 名前が小文字の `#eval F4.moduleOf ``nat.prime` は何をしますか?また、どのようなときに失敗しますか?
3. 行列の行列式がフォルダー `Data/Matrix` にないのはなぜですか?
:::
