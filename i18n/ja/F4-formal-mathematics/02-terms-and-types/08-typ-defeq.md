---
title: 定義上の平等
---

Lean が `rfl` で証明する方程式もあれば、証明が必要な方程式もあります。それらの間の境界線は、簡単な事実と難しい事実の間の境界線ではありません。`n + 0 = n` は `rfl` ですが、`0 + n = n` はそうではありません。このセクションでは、ラインがどこに走っているか、そしてその理由について説明します。

## 計算により等しい

Lean計算は、いくつかのルールに従って項を使用して計算します。 `def` で定義された名前は、その定義で置き換えることができます。 `a` に適用される関数 `fun x => b` は、`x` の代わりに `a` を追加した `b` になります。コンストラクターによって構築された用語に適用されるリカーサーは、そのコンストラクターのケースになります。これらのルールによって 2 つの項が同じ項になる場合、計算により 2 つの項は等しくなります。

::: definition def:typ-definitional-equality (Definitional equality) {lean="none: a relation of the kernel, not a proposition of Lean"}
2 つの項は、計算規則 (定義を展開し、その引数に `fun` を適用し、コンストラクターでリカーサーを計算する) によって同じ項になる場合、**定義上等しい**となります。カーネルは型をチェックするときにこの関係を決定します。 `a` と `b` が定義上等しい場合は、`rfl : a = b` になります。
:::

@fig:typ-defeq-unfold は、`2 + 2` の手順を示します。 `ℕ` の加算は、`m + 0 = m` と `m + (n + 1) = (m + n) + 1` を使用した 2 番目の引数の再帰によって定義されます。したがって、`2 + 2` は `4` を計算し、`rfl` は `2 + 2 = 4` を証明します。

::: figure fig:typ-defeq-unfold {fig=f4-typ-defeq-unfold width=1.0}
`2 + 2` という用語は段階的に計算されます。 2 番目の引数 `2` は `succ 1` であるため、`succ` のルールが適用され、`succ (2 + 1)` になります。同じルールで `succ (succ (2 + 0))` が得られ、`0` のルールで `succ (succ 2)`、つまり `4` が得られます。各ステップは 1 つの計算ルールです。
:::

```lean
example : 2 + 2 = 4 := rfl
example (n : ℕ) : n + 0 = n := rfl
example (n : ℕ) : n + 1 = Nat.succ n := rfl
example : (fun x : ℕ => x * x) 7 = 49 := rfl
```

In the second line `n` is a variable, and still the rule for `0` applies, since it looks only at the second argument. The same rule does not help with `0 + n`: the second argument is `n`, which is neither `0` nor `succ` of a term, so the computation stops.

```text
example (n : ℕ) : 0 + n = n := rfl
```

Lean はこの行をエラーで拒否します。

```text
error: Type mismatch
  rfl
has type
  ?m.9 = ?m.9
but is expected to have type
  0 + n = n
```

The term `?m.9` is a hole that Lean failed to fill: no single term `a` makes `a = a` the same as `0 + n = n` by computation.

## 帰納法による証明

The statement `0 + n = n` is true for each `n`, but its proof needs induction: the two sides are equal for each value of `n`, but not by computation with `n` unknown.

::: proposition prop:typ-zero-add (左側にゼロ)
`n : ℕ`、`0 + n = n`ごとに。
:::

::: proof
`n` の誘導により。計算により`0`、`0 + 0 = 0`となります。 If `0 + k = k`, then `0 + (k + 1)` computes to `(0 + k) + 1`, which is `k + 1` by the hypothesis. As a term, this is `Nat.rec` with the motive `fun n => 0 + n = n`, as in @sec:typ-recursion;戦術の証拠として、それは `induction` です。

```lean
theorem F4.zero_add (n : ℕ) : 0 + n = n :=
  Nat.rec (motive := fun n => 0 + n = n) rfl
    (fun _ ih => congrArg (· + 1) ih) n

theorem F4.zero_add' (n : ℕ) : 0 + n = n := by
  induction n with
  | zero => rfl
  | succ k ih => rw [Nat.add_succ, ih]
```
:::

In the step of the term proof, `congrArg (· + 1) ih` has the type `0 + k + 1 = k + 1`, and the goal is `0 + (k + 1) = k + 1`. The two types differ, but they are definitionally equal, so the kernel accepts the term. Much of the work of a proof assistant goes into such checks.

## 2 種類の平等

So Lean has two equalities.定義上の等価性は、カーネルが計算によって決定する関係であり、それを証明することはできません。 you use it, often without seeing it.等号 `a = b` は命題であり、`Prop` の型であり、証明: 2 つの辺が定義的に等しい場合は `rfl`、それ以外の場合はより長い証明を伴います。定義上の各等価性は命題の証明を与えますが、命題の各証明が定義上の等価性から得られるわけではありません。

The choice of a definition moves the line. Had addition been defined by recursion on the first argument, `0 + n = n` would be `rfl` and `n + 0 = n` would need induction. Mathlib は、`Nat.zero_add` や `Nat.add_zero` など、必要な方程式を補題として記述しているため、証明はそのような選択に依存しません。計算には `rfl` を使用し、事実には補題を使用します。

## Deciding by computation

コマンド `#reduce` は計算の結果を示し、戦術 `decide` は真実が計算できるステートメントを証明します。 The tactic finds an algorithm for the statement, runs it in the kernel, and checks that the answer is "true".

```lean
#reduce (fun x : ℕ => x + 1) 2
#reduce fun n : ℕ => n + 0
example : 10 ∣ 100 := by decide
example : ∀ k < 5, k * k < 30 := by decide
```

```text
3
fun n => n
```

すべての自然数に関する記述にはそのようなアルゴリズムはなく、`decide` はそれを証明しません。 that is the work of induction.カーネルにとって計算が長すぎる場合もあります。 The kernel of Lean computes with numerals in binary, so `2 ^ 64` is quick, but `decide` on a statement over a thousand cases can still run out of time.第 7 章では、そのような作業をより良い方法で行う戦術を示します。

::: check chk:typ-defeq
1. `rfl` は、`3 * 1 = 3`、`1 * n = n` と `n : ℕ`、`n * 1 = n` と `n : ℕ` のどれを証明しますか? `ℕ` の乗算は、`m * 0 = 0` および `m * (n + 1) = m * n + m` を使用した 2 番目の引数の再帰によって定義されます。
2. `n` の各値に対してステートメントが真であるにもかかわらず、`rfl` が `0 + n = n` を証明しないのはなぜですか?
3. Does `decide` prove `∀ n : ℕ, n + 0 = n`?なぜ？
:::
