---
title: Recursion and induction
---

`0` の 1 つのケースと `n + 1` の 1 つによって定義される `ℕ` の関数は再帰です。`n + 1` のケースは `n` の値を使用します。 F1 は、そのような定義が 1 つの関数 (@thm:recursion-theorem) を与えることを証明しました。 Lean では、定理は各帰納型に再帰型として組み込まれます。このセクションではリカーサーを示し、その中で帰納法を見つけます。

## Structural recursion

階乗には、`ℕ` のコンストラクターごとに 1 つのケースがあります。

```lean
def F4.fact : ℕ → ℕ
  | 0 => 1
  | n + 1 => (n + 1) * F4.fact n

#eval F4.fact 4
```

```text
24
```

2 番目のケースの `F4.fact n` 呼び出しは、パターン `n + 1` のコンストラクター `succ` の引数である `n` に対して行われます。各呼び出しがパターンのコンストラクターの引数に対して行われる再帰は、**構造的再帰**です。 It always stops, since each call goes one constructor down the tree of the argument, and the tree is finite. @fig:typ-recursor-flow は `F4.fact 4` の計算の後に続きます。

::: figure fig:typ-recursor-flow {fig=f4-typ-recursor-flow width=1.0}
`F4.fact 4`の計算。下に進むと、各ステップはケース `n + 1` を使用し、ケース `0` から `1` が得られるまで、`n` の値を要求します。上に進むと、各ステップが乗算されます: `1`、`1`、`2`、`6`、`24`。
:::

@sec:typ-inductive の関数 `BTree.sum` および `BTree.mirror` も構造的です。それぞれは、コンストラクター `node` の引数であるサブツリー `l` および `r` で自分自身を呼び出します。

## The recursor

For each inductive type, Lean makes one function, the recursor, from which every structural recursion on the type is built. `ℕ` の場合は `Nat.rec` です。

```lean
#check @Nat.rec
```

```text
@Nat.rec : {motive : ℕ → Sort u_1} → motive Nat.zero → ((n : ℕ) → motive n → motive n.succ) → (t : ℕ) → motive t
```

::: definition def:typ-recursor (Recursor) {lean="none: Lean makes a recursor for each inductive type, and no one declaration defines the notion"}
The **recursor** of an inductive type $T$ takes a family of types `motive : T → Sort u`, and a function for each constructor. The function for a constructor gives a value of the motive at a term built by that constructor, from the values at its arguments in $T$.依存関数 `(t : T) → motive t` を返します。 On a term built by a constructor, it computes by the function given for that constructor.
:::

For `ℕ`, the recursor takes a value `z` at `0` and a step `s`, and returns the function `f` with `f 0 = z` and `f (n + 1) = s n (f n)`.これら 2 つの方程式は計算によって成り立ちます。動機が `n` に依存しない場合、それは `α` 型であり、これは F1 の漸化定理であり、`n` も見られるステップがあります。

::: theorem thm:typ-nat-rec (ℕ のリカーサー)
`α` をタイプ、`z : α` および `s : ℕ → α → α` とします。 The function `f = Nat.rec z s` satisfies `f 0 = z` and `f (n + 1) = s n (f n)` for each `n`. Each function `g : ℕ → α` with `g 0 = z` and `g (n + 1) = s n (g n)` for each `n` is equal to `f`.
:::

::: proof
2 つの方程式は計算によって成り立つので、`rfl` がそれらを証明します。一意性については、`n` の帰納法により、`n` ごとに `g n = f n` を表示します。 At `0` both sides are `z`. If `g k = f k`, then `g (k + 1) = s k (g k) = s k (f k) = f (k + 1)`.次に、`funext` は、各 `n` における等式を関数の等式に変換します。

```lean
theorem F4.nat_rec_unique {α : Type} (z : α) (s : ℕ → α → α)
    (g : ℕ → α) (h0 : g 0 = z) (hs : ∀ n, g (n + 1) = s n (g n)) :
    g = fun n => Nat.rec (motive := fun _ => α) z s n := by
  funext n
  induction n with
  | zero => exact h0
  | succ k ih => exact (hs k).trans (congrArg (s k) ih)
```
:::

The factorial is `Nat.rec 1 (fun n r => (n + 1) * r)`. Lean は、いくつかのステップを挟んで、リカーサーによって 2 つのケースから `F4.fact` の定義を構築します。リカーサによる定義は簡潔に説明できますが、読みにくいです。 the equations are easy to read.それが、あなたがケースを作成し、Lean がリカーサーを作成する理由です。

## Induction is recursion into Prop

値がステートメントである動機を考えます: `motive = P` と `P : ℕ → Prop`。次に、`Nat.rec` は `P 0` の証明を取得し、`n` ごとに、`P n` の証明から `P (n + 1)` の証明までの関数を取得します。 It returns a proof of `P n` for each `n`.それが第 7 章の F1 の誘導原理です。

```lean
theorem F4.induction (P : ℕ → Prop) (h0 : P 0)
    (hs : ∀ n, P n → P (n + 1)) : ∀ n, P n :=
  fun n => Nat.rec (motive := P) h0 hs n
```

したがって、帰納法による証明は、値が証明となる再帰です。 F1 の戦術 `induction` はこの項を構築します。そのケース `zero` は最初の引数を与え、そのケース `succ` はステップを与え、`k` の値として `ih` を使用します。各誘導型も同様に独自の誘導原理を持っています。 `BTree` の再帰関数はツリーに対する帰納法です。これには、`leaf` のケースと、サブツリーごとに 1 つずつ、2 つの仮説を持つ `node` のケースがあります。

## メジャーによる再帰

すべての再帰が 1 つのコンストラクターで実行されるわけではありません。 Euclid のアルゴリズムは、`n % m` 上で自身を呼び出します。これは、`m` よりも小さいですが、その一部ではありません。次に、Leanは、呼び出しごとに減少する尺度である自然数と、それが減少するという証明を求めます。

```lean
def F4.gcd : ℕ → ℕ → ℕ
  | 0, n => n
  | m + 1, n => F4.gcd (n % (m + 1)) (m + 1)
termination_by m _ => m
decreasing_by exact Nat.mod_lt _ (Nat.succ_pos m)

#eval F4.gcd 84 36
```

```text
12
```

`termination_by` 行は、最初の引数であるメジャーに名前を付けます。行 `decreasing_by` は、呼び出しの最初の引数 `n % (m + 1)` が `m + 1` より小さいことを証明しています。次に、Leanはメジャーの再帰、最終的には構造的な再帰によって関数を構築します。 Lean が見つける、またはユーザーが指定する尺度がなければ、Lean は定義を拒否します。Lean の関数はすべての引数で停止する必要があり、そうでないと `False` が証明される可能性があります。 @exr:typ-ackermann には、最初の数値、次に 2 番目の数値の順に並べられた 2 つの数値のメジャーが必要です。

::: check chk:typ-recursion
1. `BTree` の構造再帰は、`BTree.node l a r` のどの引数でそれ自体を呼び出すことができますか?
2. 関数 $n \mapsto 2^n$ の動機と `Nat.rec` の 2 つの引数を記述します。
3. なぜLeanの各関数は引数ごとに停止しなければならないのでしょうか?
:::
