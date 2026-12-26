---
title: Lean の番号体系
---

このセクションでは、Leanで自然数のコピーを構築し、再帰によってそのコピーに加算を定義し、@sec:nat-arithmetic の 2 つの規則を証明します。次に、Mathlib が有理数を格納する方法を示し、@prop:rationals-gap のギャップを述べて証明します。 @sec:cardinality-in-lean と同様に、Lean を実行せずにセクションを読むことができます。すべてのリストは Lean 4 と Mathlib でチェックされました。

## 誘導型のペアノシステム

Lean には、`ℕ` または @sec:induction-in-lean という独自の自然数があります。公理が機能していることを確認するために、この型のコピーを新しい名前で作成し、Leanが `ℕ` について知っているものは何も使用しません。

```lean
inductive MyNat where
  | zero : MyNat
  | succ (n : MyNat) : MyNat
  deriving Repr
```

`inductive` という単語は、`MyNat` の要素が、各要素 `n` の `zero` および `succ n` という 2 行で構築される要素とまったく同じであることを示しています。したがって、要素は `zero`、`succ zero`、`succ (succ zero)` などになります。 `deriving Repr` 行により、Lean は要素を印刷できます。

スタート `zero` とステップ `succ` を持つタイプ `MyNat` はペアノ システム (@def:peano-system) であり、Leanは定義から 3 つの公理を証明します。 2 つの異なるコンストラクターは異なる要素を与えるため、`succ n ≠ zero`: これは公理 2 です。各コンストラクターは単射的であり、Leanは補題に `MyNat.succ.inj` という名前を付けます: これは公理 1 です。そしてLeanは帰納法原理 `MyNat.rec` を作成します。これは戦術 `induction` で使用されます: これは公理 3 です。Leanでは公理は仮定されません。これらには型の定義が付属しています。

## 再帰による定義

再帰定理 (@thm:recursion-theorem) も組み込まれています。`MyNat` の関数は、`n` の値を使用する `zero` の場合は 1 行、`succ n` の場合は 1 行で定義できます。 @eq:nq-add の 2 つのルールによる加算は次のとおりです。

```lean
namespace MyNat

def add : MyNat → MyNat → MyNat
  | m, zero => m
  | m, succ n => succ (add m n)

def toNat : MyNat → Nat
  | zero => 0
  | succ n => toNat n + 1

#eval add (succ (succ zero)) (succ zero)
-- MyNat.succ (MyNat.succ (MyNat.succ (MyNat.zero)))
#eval toNat (add (succ (succ zero)) (succ zero))   -- 3
```

`namespace MyNat` 行は、`MyNat` の下に続く名前を配置するため、`add` はフルネーム `MyNat.add` となり、Lean自身の追加と衝突しません。関数 `toNat` は、`MyNat` の要素を通常の数値に変換し、結果 $2 + 1 = 3$ を読み取ることができます。 Lean は、各再帰呼び出しがより小さい引数 (ここでは `succ n` ではなく `n`) に対して行われていることをチェックします。次に、2 行を `MyNat.rec` の 1 つの使用法に変換し、再帰定理の役割を果たします。

## 帰納法による証明

@eq:nq-add のルールは定義上成立するため、Lean は `rfl` を使用してルールを証明し、両側が同じことを計算することを確認します。 @lem:nq-add-left と @prop:nat-add-comm のルールには帰納法が必要です。

```lean
theorem add_zero (m : MyNat) : add m zero = m := rfl

theorem add_succ (m n : MyNat) : add m (succ n) = succ (add m n) := rfl

theorem zero_add (n : MyNat) : add zero n = n := by
  induction n with
  | zero => rfl
  | succ k ih => rw [add_succ, ih]

theorem succ_add (m n : MyNat) : add (succ m) n = succ (add m n) := by
  induction n with
  | zero => rfl
  | succ k ih => rw [add_succ, ih, add_succ]

theorem add_comm (m n : MyNat) : add m n = add n m := by
  induction n with
  | zero => rw [add_zero, zero_add]
  | succ k ih => rw [add_succ, succ_add, ih]
```

それぞれの証明はテキストの証明です。戦術 `induction n with` は、目標を基本ケース `zero` とステップ `succ k` に分割します。ここで、`ih` は `k` の帰納仮説です。戦術 `rw` は、目標を左から右の方程式で書き換えます。 `zero_add` では、ステップにはゴール `add zero (succ k) = succ k` があります。 `add_succ` で書き換えると `succ (add zero k) = succ k` になり、`ih : add zero k = k` で書き換えると `succ k = succ k` になり、`rw` は自動的に閉じます。 `add_comm` では、@prop:nat-add-comm の証明の順に、@eq:nq-add、@lem:nq-add-left のパート 2、帰納法仮説を使用します。

掛け算も同様に、@eq:nq-mul のルールに従います。

```lean
def mul : MyNat → MyNat → MyNat
  | _, zero => zero
  | m, succ n => add (mul m n) m

theorem zero_mul (n : MyNat) : mul zero n = zero := by
  induction n with
  | zero => rfl
  | succ k ih =>
    show add (mul zero k) zero = zero
    rw [ih]
    rfl

end MyNat
```

`show` 行は、`mul` の定義で与えられる形式でゴールを書き込むため、`ih` による書き換えで `mul zero k` を見つけることができます。演習は結合性、ルール $s(m) \cdot n = mn + n$、およびキャンセルと続きます。自然数ゲームは、この方法で @sec:nat-arithmetic のすべてのルールを一度に 1 レベルずつ証明します [@buzzard2023]。

## Mathlib の有理数

Mathlib は、`ℚ` を商セットとして構築しません。代わりに @prop:nq-lowest-terms を使用します。有理数は、分子 `num : ℤ`、分母 `den : ℕ`、`den ≠ 0` の証明、および `num` と `den` に共通の因数がないことの証明を持つ構造です。 @def:rat-pair のペアの各クラスには、そのような代表が 1 つだけあるため、2 つの記述では同じ番号が得られます。縮小された形式により、等価性のテストが容易になります。分子と分母が等しい場合、2 つの有理数は等しいと言えます。その代償として、各操作の結果が減らさなければなりません。

```lean
#eval (1 : ℚ) / 3 + 1 / 6      -- 1 / 2
#eval ((6 : ℚ) / 8).num        -- 3
#eval ((6 : ℚ) / 8).den        -- 4

example : (2 : ℚ) / 4 = 1 / 2 := by norm_num
```

戦術 `norm_num` は数値を計算して方程式を証明します。 Mathlib は実数を商として構築します。実数は、@sec:reals-preview のような有理数のコーシー数列のクラスです。

## Leanのギャップ

こちらはLeanの@prop:rationals-gapです。ステートメント `IsLUB S b` は、`b` がセット `S` の最小上限であることを示します。最初の定理は @thm:no-rational-square-two で、Mathlib の `irrational_sqrt_two` から引用されています。

```lean
theorem no_rat_sq_two (q : ℚ) : q * q ≠ 2 := by
  intro h
  apply irrational_sqrt_two
  refine ⟨|q|, ?_⟩
  have h2 : (q : ℝ) * q = 2 := by exact_mod_cast h
  rw [Rat.cast_abs, ← Real.sqrt_mul_self_eq_abs, h2]

theorem rationals_gap : ¬ ∃ b : ℚ, IsLUB {q : ℚ | q * q < 2} b := by
  rintro ⟨b, hub, hlub⟩
  have h1 : (1 : ℚ) ≤ b := hub (show (1 : ℚ) * 1 < 2 by norm_num)
  have hb : 0 < b := by linarith
  rcases lt_trichotomy (b * b) 2 with h | h | h
  · -- b is in the set, and 4b/(b^2+2) is a larger element
    have hd : 0 < b * b + 2 := by positivity
    have hp : 4 * b / (b * b + 2) * (4 * b / (b * b + 2)) < 2 := by
      rw [div_mul_div_comm, div_lt_iff₀ (by positivity)]
      nlinarith [mul_pos (sub_pos.mpr h) (sub_pos.mpr h)]
    have hle := hub hp
    rw [div_le_iff₀ hd] at hle
    nlinarith [mul_pos hb (sub_pos.mpr h)]
  · exact no_rat_sq_two b h
  · -- (b^2+2)/(2b) is a smaller upper bound
    have hc0 : 0 < (b * b + 2) / (2 * b) := by positivity
    have hc2 : 2 < (b * b + 2) / (2 * b) * ((b * b + 2) / (2 * b)) := by
      rw [div_mul_div_comm, lt_div_iff₀ (by positivity)]
      nlinarith [mul_pos (sub_pos.mpr h) (sub_pos.mpr h)]
    have hc : (b * b + 2) / (2 * b) ∈ upperBounds {q : ℚ | q * q < 2} := by
      intro q hq
      simp only [Set.mem_ofPred_eq] at hq
      by_contra hqc
      push Not at hqc
      have := mul_lt_mul'' hqc hqc hc0.le hc0.le
      linarith
    have hbc := hlub hc
    rw [le_div_iff₀ (by positivity)] at hbc
    nlinarith
```

証明 `no_rat_sq_two` は、$q^2 = 2$ を伴う有理 $q$ を、$\sqrt2 = \lvert q \rvert$ が有理であるというステートメントに変換しますが、Mathlib はこれに反論します。証明 `rationals_gap` はテキストの証明に続きます。最小上限 `b` を想定しており、`hub` は `b` が上限であることを示し、`hlub` はそれが最小上限であることを示します。 $1$がセットになっているので、$b \geq 1 > 0$。戦術 `rcases lt_trichotomy` は、$b^2 < 2$、$b^2 = 2$、$b^2 > 2$ の 3 つのケースに分割されます。

- $b^2 < 2$であればパート2の番号$\frac{4b}{b^2 + 2}$がセットに入っているのでせいぜい$b$となり、`nlinarith`は$b^2 < 2$との矛盾が見つかります。
- $b^2 = 2$ の場合は、`no_rat_sq_two` によって除外されます。
- $b^2 > 2$ の場合、パート 3 の数値 $c = N(b) = \frac{b^2 + 2}{2b}$ が上限となるため、`hlub` による $b \leq c$、`nlinarith` は $c < b$ との矛盾を見つけます。

戦術 `positivity`、`linarith`、`nlinarith` は代数のステップを証明します。`positivity` は式が正であることを示し、`linarith` は線形不等式を結合し、`nlinarith` は仮説を掛け合わせます。補題 `div_lt_iff₀` とその関連物は分母をクリアします。テキストは @eq:nq-newton を使って手動で行う作業、戦術は検索によって行います。

::: check chk:nq-lean
1. 補題 `MyNat.succ.inj` は 3 つのペアノ公理のうちどれを表しますか?
2. 証明 `succ_add` で、最初の書き換え前のステップ `succ k` の目標は何ですか?
3. `#eval ((10 : ℚ) / (-4)).den` は何を印刷しますか?なぜ $-4$ ではないのですか?
:::
