---
title: リーンでの誘導
---

このセクションでは、Leanの章の 2 つの証明 (ガウス和と奇数の和) を実行します。 @sec:functions-in-lean と同様、読み取るために Lean を実行する必要はありません。目的は、機械がチェックする形式で基本ケースと帰納的ステップを確認することです。また、Leanが与える 2 つの目標の形も学びます。

## Leanにおける自然数

Leanは、自然数を @def:natural-numbers のように、ゼロと後続値によって定義します。

```lean
inductive Nat where
  | zero : Nat
  | succ (n : Nat) : Nat
```

これは、自然数は `zero`、または自然数 `n` の場合は `succ n` のいずれかであり、他には存在しないことを示しています。Leanは、`Nat` の場合は `ℕ`、`zero` の場合は `0`、`succ n` の場合は `n + 1` と書き込みます。 「他には存在しない」という言葉は帰納公理です。この定義から、Lean は帰納法 `Nat.rec` を自ら作成し、`ℕ` の再帰による定義を受け入れます。

## 再帰によって定義される合計

これは、@def:sum-notation のように再帰によって定義された合計 $0 + 1 + \dots + n$ です。

```lean
def sumTo : ℕ → ℕ
  | 0 => 0
  | n + 1 => sumTo n + (n + 1)

#eval sumTo 100   -- 5050
```

`|` の 2 行は、再帰の 2 つの方程式、つまり 0 の値と、$n$ の値からの $n + 1$ の値です。 Lean は、右側の `sumTo` の各呼び出しがより小さい番号であることをチェックするため、@prop:recursion-unique が言うように、定義では 1 つの関数が修正されます。コマンド `#eval` は、@sec:induction-proofs のストーリーの値 5050 を計算します。

## 戦術誘導

この関数のガウス和 @prop:gauss-sum です。 `ℕ` の除算は切り捨てられるため、除算なしで $2 \cdot \operatorname{sumTo}(n) = n(n + 1)$ として記述します。

```lean
theorem two_mul_sumTo (n : ℕ) : 2 * sumTo n = n * (n + 1) := by
  induction n with
  | zero => rfl
  | succ k ih =>
    rw [sumTo, mul_add, ih]
    ring
```

戦術 `induction n` は、ゴールに @thm:induction を適用します。 `ℕ` の定義の各行に 1 つずつ、合計 2 つの目標が残ります。

- 目標 `zero` は基本ケース `2 * sumTo 0 = 0 * (0 + 1)` です。両方の側が 0 になるように計算し、`rfl` (「反射性」の意味) は、それらを計算することによってそれらが等しいことを確認します。
- 目標 `succ k ih` は帰納的ステップです。 Lean はそれに番号 `k` を与え、帰納仮説 `ih : 2 * sumTo k = k * (k + 1)` を与えます。目標は`2 * sumTo (k + 1) = (k + 1) * (k + 1 + 1)`です。

`succ` の後の `k` および `ih` という名前は私たちが選択したものです。 @sec:induction-proofsのテンプレートにおける「$k \in \mathbb{N}$とし、$P(k)$とする」という役割を果たします。

帰納的ステップでは、`rw [sumTo]` が定義の 2 番目の式で `sumTo (k + 1)` を書き換えるので、ゴールは `2 * (sumTo k + (k + 1)) = ...` になります。次に、`mul_add` をブラケットに乗算して `2 * sumTo k + 2 * (k + 1)` にします。ここで、`rw [ih]` は帰納法仮説を使用し、`2 * sumTo k` を `k * (k + 1)` に置き換えます。残っているのは方程式です
$$ k(k + 1) + 2(k + 1) = (k + 1)(k + 2) , $$
それは学校の代数です。戦術 `ring` は、可換環の規則に従う方程式を証明し、目標を達成します。これは、@prop:gauss-sum の証明の一連のステップです。

## Mathlib の和

Mathlib は、合計 $\sum_{i=0}^{n-1} f(i)$ を `∑ i ∈ Finset.range n, f i` として書き込みます。ここで、`Finset.range n` は、$n$ 要素を持つ有限集合 $\{0, 1, \dots, n - 1\}$ です。補題 `Finset.sum_range_succ` は、@def:sum-notation の再帰規則です。
$$ \sum_{i=0}^{n} f(i) = \left( \sum_{i=0}^{n-1} f(i) \right) + f(n) . $$
これにより、Mathlib 和に対するガウス和の証明は同じ形状になります。

```lean
theorem gauss_sum (n : ℕ) :
    2 * (∑ i ∈ Finset.range (n + 1), i) = n * (n + 1) := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, mul_add, ih]
    ring
```

基本ケースは `2 * (∑ i ∈ Finset.range 1, i) = 0 * (0 + 1)` になり、戦術 `simp` は両側を 0 に単純化します。奇数の合計 @ex:ind-odd-sum は、用語が異なる同じ証明です。

```lean
theorem odd_sum (n : ℕ) :
    ∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2 := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, ih]
    ring
```

ここで、合計には $n$ 項、つまり $1 + 3 + \dots + (2n - 1)$ が含まれるため、ステートメントを 1 つシフトする必要はありません。帰納的ステップでは、2 回の書き換え後の目標は $k^2 + (2k + 1) = (k + 1)^2$ であり、`ring` がそれを証明します。

Mathlib では、この章の結果の多くが独自の名前で提供されています。ガウス和は `Finset.sum_range_id_mul_two` で、形式は $(\sum_{i < n} i) \cdot 2 = n(n - 1)$ です。幾何和 @prop:finite-geometric-sum は `geom_sum_eq` です。二項定理は `add_pow` です。階乗、フィボナッチ数、および二項係数は、`Nat.factorial`、`Nat.fib`、および `Nat.choose` です。 Mathlib は、@def:binomial-coefficient と同様にパスカルの規則によって `Nat.choose` を定義し、パスカルの規則は補題 `Nat.choose_succ_succ` です。 $m$からの誘導は@cor:ind-start-at-mと同様に`Nat.le_induction`、強誘導は`Nat.strong_induction_on`となります。ある自然数が持つ性質の @thm:well-ordering の最小要素は `Nat.find` です。

::: check chk:ind-lean
1. `induction n` が `P n` ステートメントに残す 2 つの目標は何ですか?
2. 証明 `two_mul_sumTo` では、`rw [sumTo, mul_add, ih]` の後に目標は何と書かれていますか?
3. `two_mul_sumTo` のステートメントで $\operatorname{sumTo}(n) = n(n + 1)/2$ ではなく $2 \cdot \operatorname{sumTo}(n)$ が使用されるのはなぜですか?
:::
