---
title: 演習
---

::: exercise exr:cls-point-frac {level=1 lean=true}
(a) $\mathbb{R}$ の閉区間に対して構造体 `F4.Interval` を定義します: 2 つの実数フィールド `lo` および `hi`、および `lo ≤ hi` の証明。間隔 $[0, 1]$ を構築します。区間の長さ `hi - lo` を定義し、それが負にならないことを証明します。

(b) 正の分数、つまり 2 つの自然数 `num` および `den` の構造 `F4.PFrac` を、両方が正であることの証明とともに定義します。分数 $3/4$ を 4.1 項の 3 つの方法で書きます。
:::

::: exercise exr:cls-add-zero {level=1 lean=true}
整数座標 `x` および `y`、`deriving Repr` を持つ平面のベクトルの構造体 `F4.IVec` を定義します。 `Add` と `Zero` のインスタンスを与え、$(1, 2)$ と $(3, 4)$ の合計を `#eval` で評価します。次に、すべてのベクトルについて `v + 0 = v` と `v + w = w + v` を証明します。
:::

::: exercise exr:cls-synth-five {level=1 lean=true}
`Mul ℤ`、`LinearOrder ℝ`、`CommRing ℤ`、`Fintype Bool`、および `DecidableEq String` で `#synth` を実行します。それぞれの例について、それが何を意味するのかを述べ、それが必要なこの本の戦術またはコマンドの名前を挙げてください。
:::

::: exercise exr:cls-read-print {level=1}
`#print Monoid` の出力は次のとおりです。

```text
class Monoid.{u_2} (M : Type u_2) : Type u_2
number of parameters: 1
parents:
  Monoid.toOne : One M
  Monoid.toMul : Mul M
  Monoid.toSemigroup : Semigroup M
  Monoid.toMulOneClass : MulOneClass M
  Monoid.toNPow : NPow M
fields:
  One.one : M
  Mul.mul : M → M → M
  Semigroup.mul_assoc : ∀ (a b c : M), a * b * c = a * (b * c)
  MulOneClass.one_mul : ∀ (a : M), 1 * a = a
  MulOneClass.mul_one : ∀ (a : M), a * 1 = a
  NPow.npow : ℕ → M → M :=
    npowRecAuto
  Monoid.npow_zero : ∀ (x : M), x ^ 0 = 1 := by
    intros; rfl
  Monoid.npow_succ : ∀ (n : ℕ) (x : M), x ^ (n + 1) = x ^ n * x := by
    intros; rfl
constructor:
  Monoid.mk.{u_2} {M : Type u_2} [toOne : One M] [toMul : Mul M] (mul_assoc : ∀ (a b c : M), a * b * c = a * (b * c))
    (one_mul : ∀ (a : M), 1 * a = a) (mul_one : ∀ (a : M), a * 1 = a) [toNPow : NPow M]
    (npow_zero : ∀ (x : M), x ^ 0 = 1 := by intros; rfl)
    (npow_succ : ∀ (n : ℕ) (x : M), x ^ (n + 1) = x ^ n * x := by intros; rfl) : Monoid M
field notation resolution order:
  Monoid, One, Mul, Semigroup, MulOneClass, NPow, MulOne
```

(a) どのフィールドがデータで、どのフィールドが証明ですか? (b) どのフィールドにデフォルト値がありますか?それは何ですか? (c) `One M` と `Mul M` からインスタンスを作成する場合、`Monoid.mk` にどの引数を指定する必要がありますか? (d) 乗算から定義できるのに、なぜ $x^n$ が体なのでしょうか?
:::

::: exercise exr:cls-subtype {level=1 lean=true}
$n$ を $2n$ に送信する関数 `F4.double : ℕ → {k : ℕ // Even k}` を定義し、`F4.double 21` の値を評価します。次に、`def F4.bad : {k : ℕ // Even k} := ⟨3, by decide⟩` が拒否される理由を説明します。
:::

::: exercise exr:cls-complex {level=2 lean=true}
2 つの実フィールド `re` および `im` と属性 `@[ext]` を持つ構造体 `F4.Complex'` を定義します。 `Zero`、`One`、`Add`、`Neg`、`Mul` のインスタンスを乗算 $(a + bi)(c + di) = (ac - bd) + (ad + bc)i$ で与えます。 `i` を定義し、`i * i = -1` を証明します。
:::

::: exercise exr:cls-zmod5 {level=2 lean=true}
`F4.Z5` を 1 つのフィールド `val : Fin 5` と `deriving DecidableEq, Fintype` を持つ構造体として定義します。 `Fin 5` の加算は、`⟨0⟩` とその逆の `⟨-a.val⟩` による `Z5` の乗算になります。 `Group.ofLeftAxioms` で `Group Z5` のインスタンスを与え、`decide` で 3 つの公理を証明します。なぜここで `decide` が機能するのでしょうか?
:::

::: exercise exr:cls-push-cast {level=2 lean=true}
`push_cast` を使用して、各 `n : ℕ` を証明します。

```lean
example (n : ℕ) : (n : ℝ) * 2 = ((2 * n : ℕ) : ℝ) := sorry
example (n : ℕ) : (((n + 1) ^ 2 : ℕ) : ℝ) = (n : ℝ) ^ 2 + 2 * n + 1 := sorry
```

次に、同じ方法が `((n - 1 : ℕ) : ℝ) = n - 1` で失敗する理由を述べます。
:::

::: exercise exr:cls-decidable-pred {level=2 lean=true}
`F4.IsSmall (n : ℕ) : Prop := n < 10` を定義します。 `(List.range 15).filter F4.IsSmall` という用語は最初は拒否されます。 `inferInstanceAs` を持つ `DecidablePred F4.IsSmall` のインスタンスを与えてフィルターを実行し、`decide` によって `F4.IsSmall 7` を証明します。
:::

::: exercise exr:cls-coefun {level=2 lean=true}
マップ $x \mapsto ax + b$ に対して、2 つの実フィールド `a` および `b` を持つ構造体 `F4.Affine` を定義します。 `f 3` が `f : F4.Affine` に対して意味をなすように `CoeFun` のインスタンスを与え、$a = 2$ と $b = 1$ を含むマップが $3$ を $7$ に送信することを証明します。 `pp.coercions false` で強制法を示します。
:::

::: exercise exr:cls-search-fails {level=2 compute=true}
`examples/F4/instances` の検索では、解決された目標のテーブルは保持されますが、失敗した目標のテーブルは保持されないため、`AddCommMonoid ℕ` の検索で `Ring ℕ` を 2 回試行します。失敗した目標の表を追加します。 `AddCommMonoid ℕ` の検索では現在、いくつのルールが試行されますか?規則表に周期がある場合、失敗表は間違った答えを与える可能性がありますか?
:::

::: exercise exr:cls-monoid-class {level=3 lean=true}
演算 `op`、単位 `e`、およびモノイドの 3 つの公理を使用してクラス `F4.MonoidC` を定義します。 `List.append` と空のリストを含む `List β` のインスタンスを指定します。次に、インスタンスを持つタイプごとに、ユニットが一意であることを 1 回証明します。つまり、各 `a` が `op f a = a` の場合は、`f = e` になります。補題を自然数のリストに適用します。
:::

::: exercise exr:cls-module-q2 {level=3 lean=true}
スカラー乗算 `fun i => c * v i` を使用して、クラスのフィールドから `Module ℚ (Fin 2 → ℚ)` の値を構築します。次に、それを Mathlib のインスタンスと比較します。2 つの値は `rfl` によって等しいか?これは Mathlib のインスタンスについて何を示していますか?
:::

::: exercise exr:cls-diamond {level=3 lean=true}
タイプ `ℤ` は、2 つの方法で `Module ℤ ℤ` のインスタンスを取得します。1 つはその加法グループからの `AddCommGroup.toIntModule` による方法、もう 1 つはそのリングからの `Semiring.toModule` による方法です。 `rfl` によって 2 つが一致することを証明します。次に、計算を行わずに、各加法グループについて一致しなければならない理由を見つけます。
:::

::: exercise exr:cls-bundled {level=3 lean=true}
`ℝ` の 2 つの線形マップの合計が 2 回線形であることを証明します。バンドルされていない形式では、`f g : ℝ → ℝ` と `IsLinearMap ℝ f` および `IsLinearMap ℝ g` は、`IsLinearMap ℝ (fun x => f x + g x)` を証明します。バンドルされた形式 `f g : ℝ →ₗ[ℝ] ℝ` に合計を書き、`(f + g) x = f x + g x` を証明します。どのフォームにさらに作業が必要ですか?また、その作業はどこに行きましたか?
:::

::: exercise exr:cls-forgetful {level=4 lean=true source=affeldt2020}
クラス `AddMonoid` には、複数の $n \cdot x$ に対するフィールド `nsmul : ℕ → M → M` があり、デフォルト値は $x$ をそれ自身に $n$ 回加算するものです。 Mathlib がこの関数をクラスに配置する理由を、`Module ℕ ℤ` のダイヤモンドを例にして説明します。補題 `nsmul_eq_mul` と、`Module ℕ ℤ` には 1 つの値があるという事実を使用します。アフェルトらの論文では、このパターンを忘却遺伝と名付けています。
:::

::: exercise exr:cls-outparam {level=4 lean=true source=avigad2024tpil}
フィールド `elems : C → List E` を持つクラス `F4.Container (C : Type) (E : outParam Type)` を定義し、要素 `Char` を持つ `String` のインスタンスを与え、`F4.Container.elems "abc"` を評価します。次に、`outParam` を削除して、再度評価します。同じく`outParam`である`HAdd`の第3引数との違いを説明します。
:::
