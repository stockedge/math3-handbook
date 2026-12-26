---
title: 平等と書き換え
---

計算のほとんどのステップでは、項が等しい項に置き換えられます。 Lean では、これらの手順は `rw` によって行われる書き換えです。このセクションはそれを開きます。このセクションでは、等価性が第 2 章の帰納的タイプであり、書き換えがそのエリミネーターの 1 つの使用方法であることが示されています。

## タイプ Eq

ステートメント `a = b` はタイプ `Eq a b` です。 Lean は、これを 1 つのコンストラクターを持つ帰納型として定義します。

```lean
#print Eq
```

```text
inductive Eq.{u_1} : {α : Sort u_1} → α → α → Prop
number of parameters: 2
constructors:
Eq.refl : ∀ {α : Sort u_1} (a : α), a = a
```

1 つのコンストラクター `Eq.refl a` は `a = a` を証明しますが、それ以外は何も証明しません。したがって、方程式の証明を構築する唯一の方法は、@sec:typ-defeq の計算までの `rfl` です。`2 + 2` は `4` まで計算するため、`rfl : 2 + 2 = 4` チェックします。補題または `ring` による方程式の他の証明は、最終的には `rfl` とエリミネーターから構築された項です。

エリミネーターは、`a = b` の証明の使用方法を示します。言い換えると、プロパティが `a` および `a = b` を保持する場合、プロパティは `b` を保持します。これは、F1 で「等号の置換」と呼ばれるルールです。Leanはそれをいくつかの形で持っています。 `rw` が使用するものは、`Eq.mpr` と `congrArg` です。

```lean
#check @Eq.mpr
#check @congrArg
```

```text
@Eq.mpr : {α β : Sort u_1} → α = β → β → α
@congrArg : ∀ {α : Sort u_1} {β : Sort u_2} {a₁ a₂ : α} (f : α → β), a₁ = a₂ → f a₁ = f a₂
```

`congrArg f h` は `h : a₁ = a₂` を `f a₁ = f a₂` に変換します。等しい入力は等しい出力を与えます。 `Eq.mpr` は、2 つのタイプ `α = β` の間の方程式を取得し、`β` の項を `α` の項に変換します。 `α` および `β` ステートメントでは、新しいステートメントの証明が古いステートメントの証明に変わります。

## rw が構築するもの

`h : a = b`でゴール`a + 1 = b + 1`を目指しましょう。戦術 `rw [h]` は、ゴール内の各 `a` を `b` に置き換えます。次に、目標は `b + 1 = b + 1` で、`rw` は `rfl` でそれを閉じます。これは書き換えのたびに試行されます。 `show_term` は次の用語を示します。

```lean
example (a b : ℕ) (h : a = b) : a + 1 = b + 1 := by
  show_term rw [h]
```

```text
Try this:
  [apply] exact Eq.mpr (id (congrArg (fun _a => _a + 1 = b + 1) h)) (Eq.refl (b + 1))
```

用語を内側から読んでください。関数 `fun _a => _a + 1 = b + 1` は、`a` があった場所に穴があるゴールです。それが書き換えの*動機*です。 `congrArg` はそれを `h` に適用し、`(a + 1 = b + 1) = (b + 1 = b + 1)` の証明を与えます。 `id` は何も変更しません。次に、`Eq.mpr` は、新しい目標の証明 `Eq.refl (b + 1)` を古い目標の証明に変換します。 @fig:tac-rewrite に手順を示します。

::: figure fig:tac-rewrite {fig=f4-tac-rewrite width=1.0}
`rw [h]` が `h : a = b` で行うこと。目標は `a` を抽象化することで動機になり、`b` に適用された動機が新しい目標となり、`rfl` で終了します。この用語では、動機の `congrArg` と `h` は古い目標と新しい目標の間の方程式です。次に、`Eq.mpr` は、新しい目標の証明を古い目標の証明に変換します。
:::

::: proposition prop:tac-rw-is-eq-rec (A rewrite is an application of the eliminator of Eq) {lean="none: a fact about the terms that a tactic builds; the show_term run above shows one case"}
`h : a = b` とし、目標を `P a` とします。ここで、`P` は、各 `a` が抽象化された目標です。次に、`rw [h]` は目標を `P b` に変更し、古い目標の代わりに置かれる用語は `Eq.mpr (congrArg P h) ?new` となり、`?new : P b` が新しい目標になります。 `rw [← h]` では、`a` と `b` の役割が入れ替わります。
:::

::: proof
`congrArg P h` の型は `P a = P b` で、この式を使用した `Eq.mpr` は、`P b` の項を `P a` の項に変換します。つまり、この用語は古い目標のタイプを持ち、その 1 つの穴が新しい目標です。 `Eq.mpr` 自体は `▸` で定義されており、三角形は帰納型 `Eq` のリカーサ `Eq.rec` のアプリケーションを表します。 `rw [← h]` の場合、この戦術では `h` の代わりに方程式 `h.symm : b = a` を使用します。
:::

同じ用語を手書きで書くこともできます。動機 `P` が変数として与えられると、項には `id` は必要ありません。

```lean
theorem F4.rw_term (P : ℕ → Prop) (a b : ℕ) (h : a = b) (hb : P b) : P a :=
  Eq.mpr (congrArg P h) hb
```

書き換えのリストは、式ごとに 1 つずつ、これらの項の連鎖です。矢印 `←` は右から左への方程式を使用します。

```lean
example (a b c : ℕ) (h1 : a = b) (h2 : c = b) : a = c := by
  rw [h1, ← h2]
```

`rw [h1]` の次の目標は `b = c` です。 `rw [← h2]` の後、各 `b` は `c` に置き換えられるため、目標は `c = c` となり、`rfl` で終了します。方程式の左辺が目標に現れない場合、書き換えは失敗します。また、左側が表示されるすべての場所が書き換えられますが、必要以上に多くの場所が書き換えられる可能性があります。 `nth_rw` と `conv` は、重要な場合に場所を選択します。

## 等関数と等集合

2 つの関数は、各点で一致する場合に等しいです。これは *関数拡張性* のルールであり、戦術 `funext x` はこれを適用します。つまり、新しい変数 `x` の目標 `f = g` を `f x = g x` に変更します。

```lean
example : (fun x : ℕ => x + 0) = (fun x => x) := by
  funext x
  rfl
```

Lean 4 では、関数拡張性は `funext` という定理です。これはセクション 3.7 の公理 `Quot.sound` から証明されます。公理のない第 2 章の型理論では証明できません。

セットの場合、戦術 `ext x` は同じことを行います。つまり、同じ要素を持つ 2 つのセットは等しいです。これは、`A = B` を `x ∈ A ↔ x ∈ B` に変換します。これは、「一方の要素のそれぞれが他方の要素である」という F1 の証明です。

```lean
example (A B : Set ℕ) : A ∩ B = B ∩ A := by
  ext x
  constructor
  · rintro ⟨ha, hb⟩
    exact ⟨hb, ha⟩
  · rintro ⟨hb, ha⟩
    exact ⟨ha, hb⟩
```

`ext x` の後の目標は次のとおりです。

```text
A B : Set ℕ
x : ℕ
⊢ x ∈ A ∩ B ↔ x ∈ B ∩ A
```

戦術 `rintro` は、新しい仮説に基づく `intro` の後に `rcases` が続きます。`x ∈ A ∩ B` はペアであるため、パターン `⟨ha, hb⟩` はその 2 つの部分に名前を付けます。戦術 `ext` は、Mathlib の拡張性補題を持つあらゆる型 (関数、セット、ペア、行列、線形マップ) に対して機能します。

戦術 `congr` はその逆です。 `congrArg` により、ゴール `f x = f y` が `x = y` に変わります。数値を使用すると、さらに多くのレベルが下がります。

```lean
example (f : ℕ → ℕ) (a b : ℕ) (h : a = b) : f (a + 1) = f (b + 1) := by
  congr 1
  rw [h]
```

`congr 1` の次の目標は `a + 1 = b + 1` です。裸の `congr` はさらに `a = b` に進み、仮説 `h` で閉じます。関数が同じでない場合は、`congr` に注意してください。`f x = g y` から目標は `f = g` と `x = y` になり、方程式が true の場合、最初の目標は false になる可能性があります。

## カルク付きチェーン

紙の上の計算は $a = b \le c = d$ という連鎖であり、各ステップには理由があります。 Lean では、同じチェーンは `calc` ブロックです。各行は、次の項、関係、およびステップの証明を示します。

```lean
example (a b : ℝ) : 2 * a * b ≤ a ^ 2 + b ^ 2 := by
  calc 2 * a * b = 2 * a * b + 0 := by ring
    _ ≤ 2 * a * b + (a - b) ^ 2 := by gcongr; positivity
    _ = a ^ 2 + b ^ 2 := by ring
```

行の先頭の `_` は、前の行の右側を表します。Leanは、関係の各ペアの推移性の補題を使用してステップを結合します。`=`、次に `≤` は `≤` を与え、`≤`、次に `<` は `<` を与えます。 @fig:tac-calc-chainはチェーンを示します。中間のステップでは、`gcongr` を使用します。これは、$2ab + 0 \le 2ab + (a - b)^2$ を $0 \le (a - b)^2$ に縮約し、`positivity` は、平方が負ではないことを証明します。

::: figure fig:tac-calc-chain {fig=f4-tac-calc-chain width=1.0}
`calc` の $2ab \le a^2 + b^2$ の証明。各行には関係、用語、およびその証明があります。最初と最後のステップは `ring` で証明される方程式で、中間のステップは不等式です。方程式の中の 1 つの `≤` により、チェーン全体が `≤` になります。
:::

ステップは用語にすることもできます。次の証明では、2 つのステップが Mathlib の補題であり、仮説に適用されます。

```lean
example (a b : ℝ) (hab : 0 ≤ a) (h : a ≤ b) : a * a ≤ b * b :=
  calc a * a ≤ b * a := mul_le_mul_of_nonneg_right h hab
    _ ≤ b * b := mul_le_mul_of_nonneg_left h (hab.trans h)
```

最初のステップでは右側の `a ≤ b` に `a ≥ 0` を乗算し、2 番目のステップでは左側に `b ≥ 0` を乗算します。ここで、`hab.trans h : 0 ≤ b` は推移性に由来します。 `calc` ブロックは用語であるため、この証明には `by` はありません。

::: check chk:tac-rewrite
1. 目標は`f (a + a) = f (2 * a)`、`h : a + a = 2 * a`です。 `rw [h]`の動機、そして新たな目標とは？
2. `rw [h]` と `h : x = y` がゴール `y + 1 = 3` で失敗するのはなぜですか? `rw [← h]` は何を与えるでしょうか?
3. チェーン `a < b`、`b = c`、`c ≤ d` はどのような関係を証明しますか?
:::
