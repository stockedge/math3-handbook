---
title: ソリューション
---

## 小切手の答え

::: answer chk:auto-simp
1. ゴールを通常の形に置き換えて停止します。証明は新しい目標に向かって進みます。 `simp` は、`simp made no progress` で何も書き換えることができない場合にのみ失敗します。
2. `2 * n` を `F4.double n` に書き換え、`F4.double_eq` は `F4.double n` を `2 * n` に書き戻すため、2 つの補題がループします。右側も左側ほど単純ではありません。
3. `simp?` が出力する `simp only [...]` 行。補題に名前を付けているため、単純セットを変更しても動作は変わりません。
:::

::: answer chk:auto-numbers
1. `decide` は、カーネル内で定義を展開することによって `Decidable (Nat.Prime n)` のインスタンスを評価します。1009 については、これは再帰の限界に達します。 `norm_num` は、最小の因数と数値に関するカーネルの高速演算によって素数を証明するため、数値のサイズはそれほど重要ではありません。
2. 1 つ目ははいです。$2x$ は偶数であるため、方程式 $2x = 1$ には整数解がありません。これは `ℤ` に対する線形推論です。 2 番目は「いいえ」です。`omega` の場合、`x * x` はアトム $a$ であり、考えられる反例 $a \le -1$ を報告します。 `nlinarith` または `positivity` を使用します。
3. いいえ。$a = 5$ および $b = 7$ の場合、左側は $0$、右側は $-2$ です。 $b \le a$の場合は真です。
:::

::: answer chk:auto-algebra
1. 1 つ目はそうです。これはすべての可換環に当てはまります。 2 番目は「いいえ」です。通常の形式では `ZMod 2` で $2 = 0$ が使用されないため、`ring` は `a * b * 2 + a ^ 2 + b ^ 2 = a ^ 2 + b ^ 2` を残します。 `grind` という戦術がそれを証明しています。
2. 2 つの方程式の差: `linear_combination h1 - h2` (`h1 : 2 * x + y = 3` と `h2 : x + y = 2`)。
3. Leanでは、$x / 0 = 0$ なので、`x * (x + 1) / x = x + 1` は $x = 0$ に対して false になります。戦術は誤った目標を証明することはできません。 `field_simp` はコンテキスト内の仮説を使用し、数値に関する $2 \ne 0$ などの副条件を証明しますが、$x \ne 0$ は計算できる事実ではありません。
:::

::: answer chk:auto-inequalities
1. 仮説を $x - 2 \le 0$、$y - 3 \le 0$、$6 - x - y \le 0$ として書き込みます。係数 $1, 1, 1$ を加えた合計は $1 \le 0$ です。
2. The point $x = 8/7$, $y = 10/7$ satisfies $x + 2y = 4$ and $3x - y = 2$, and $x > 1$. A certificate for `x ≤ 1` would prove that $x \le 1$ holds at every point of the set, so it cannot exist.
3. `0 < x ^ 2` is false for $x = 0$, and a square gets only the sign $\ge 0$. In `x ^ 2 + 1` the square is $\ge 0$ and $1 > 0$, so the sum is $> 0$.
:::

::: answer chk:auto-search
1. No. For $p$ false and $q$ true, $p \to q$ and $\neg p$ hold, and $\neg q$ does not. `tauto` は失敗し、そのメッセージに目標が示されます。
2. The classes are $\{b, f(a)\}$, $\{c, f(b)\}$, $\{a\}$ and $\{f(c)\}$, and the negated goal $f(c) \ne c$ does not meet a contradiction. The goal is not provable: take $f(n) = n + 1$, $a = 0$, $b = 1$ and $c = 2$.
3. Propositional logic is decidable, and `tauto` is complete for it. `aesop` searches with a finite set of rules and limits, in a logic where no complete search exists, so it can stop before it finds a proof.
:::

::: answer chk:auto-limits
1. The goal is false; the goal is outside the class of the tactic, for example through an atom;または、戦術が不完全か、期限切れです。 A counterexample, such as the one that `omega` prints, shows the first.エラー メッセージ内の原子は 2 番目を示しています。 A smaller case, or a larger `maxHeartbeats`, shows the third.
2. Heartbeats count the allocated memory, which is the same on each machine. Seconds depend on the machine and its load, so a limit in seconds would make a proof pass on one machine and fail on another.
3. Name the lemma, or ask `simpa` to close the goal:

```lean
example (a b : ℕ) (h : a = b) : a + 0 = b := by rw [add_zero]; exact h
example (a b : ℕ) (h : a = b) : a + 0 = b := by simpa using h
```

The second form still uses the simp set, but it closes the goal, so a change of the simp set cannot leave a different goal for the next line.
:::

## ソリューション

::: solution exr:auto-one-tactic
`ring` proves the identity, and `norm_num` the numerals and the prime. `omega` proves the remainders, `linarith` the chain, and `positivity` the sum of an exponential and a square. `tauto` proves the logic, `fun_prop` the continuity, `field_simp` the fraction with `hx`, and `gcongr` the sum.

```lean
example (x : ℝ) : (x + 1) ^ 2 = x ^ 2 + 2 * x + 1 := by ring
example : (7 : ℝ) / 2 - 1 / 2 = 3 := by norm_num
example (n : ℕ) (h : n % 4 = 3) : n % 2 = 1 := by omega
example (x y z : ℝ) (h1 : x < y) (h2 : y < z) : x < z + 1 := by linarith
example (x : ℝ) : 0 < Real.exp x + x ^ 2 := by positivity
example (p q : Prop) : p ∧ q → q ∧ p := by tauto
example : Continuous (fun x : ℝ => Real.exp x * x) := by fun_prop
example : Nat.Prime 101 := by norm_num
example (x : ℝ) (hx : x ≠ 0) : 1 / x * x = 1 := by field_simp
example (a b c : ℝ) (h : a ≤ b) : a + c ≤ b + c := by gcongr
```
:::

::: solution exr:auto-simp-question
At the pin of this book, `simp?` printed these lines, in order:

```text
simp only [List.append_nil]
simp only [mul_one, add_zero, pow_one]
simp only [lt_add_iff_pos_left, Order.lt_add_one_iff, zero_le]
simp only [Std.le_refl, inf_of_le_left]
simp only [ne_eq, Decidable.not_not]
```

3 番目と 4 番目は推測するのが難しいです。 For `0 < n + 1`, the simp set rewrites the goal through a lemma on orders, and `s ∩ s` is the infimum `s ⊓ s` of the lattice of sets. Another version of Mathlib may print other names.
:::

::: solution exr:auto-which-tactic
表はピンでの結果を示しています。マークは、その戦術が目標を証明することを意味します。

|目標 | `ring` | `linarith` | | |
| --- | --- | --- | --- | --- |
| $(a + b)^2 = a^2 + 2ab + b^2$ |はい |はい | | |
| $2x \le x + y$ | |はい | | |
| `ℕ`の$n - 3 \le n$ | | |はい | |
| $0 \le x^2 + y^2$ | | | |はい |
| $n \% 2 = 0 \lor n \% 2 = 1$ | | |はい | |
| `ℤ`の$x < 3 \to x \le 2$ | |はい |はい | |
| $0 < 2^n$ | | | |はい |
| $a/2 + a/2 = a$ | |はい | | |
| $0 \le x^2 - 2x + 1$ | | | | |
| $n \cdot 0 + 5 = 5$ |はい |はい |はい | |

`omega` は `ℕ` および `ℤ` に対してのみ機能し、`positivity` は `0 < e`、`0 ≤ e`、または `e ≠ 0` の形式のゴールに対してのみ機能します。マークが2つあるのは驚きです。 `linarith` は、開始前に積とべき乗を乗算して単項式にするため、最初の方程式を証明します。次数 2 の各単項式は原子になり、これらの原子の両辺は同じ一次式になります。 `linarith` も 6 番目のゴールになります。`ℤ` では $x < 3$ が $x + 1 \le 3$ に置き換えられます。目標 $0 \le x^2 - 2x + 1$ には正方形の $(x - 1)^2$ が必要です。`positivity` には違いがあり、他のものには正方形がありません。

```lean
example (x : ℝ) : 0 ≤ x ^ 2 - 2 * x + 1 := by nlinarith [sq_nonneg (x - 1)]
```
:::

::: solution exr:auto-simp-lemma
```lean
def F4.triple (n : ℕ) : ℕ := 3 * n

@[simp] theorem F4.triple_add (a b : ℕ) :
    F4.triple (a + b) = F4.triple a + F4.triple b := by
  unfold F4.triple; ring

example (a b c : ℕ) :
    F4.triple (a + b + c) = F4.triple a + F4.triple b + F4.triple c := by
  simp only [F4.triple_add]
```

`simp?` は `simp only [F4.triple_add, Nat.add_left_cancel_iff]` を出力します。この行を実行すると、未使用の simp 引数のリンターは `Nat.add_left_cancel_iff` が必要ないと言っているため、上記の証明では `F4.triple_add` のみが保持されます。補題は、`Nat.cast_add` がキャストをプッシュするのと同様に、`F4.triple` を内側の変数にプッシュします。その後、他の単純な補題を合計に適用できます。同じ単純セット内の他の方向では、`F4.f_eq` と `F4.g_eq` が行うように、2 つの補題が前後に書き換えられます。
:::

::: solution exr:auto-linear-combination
(a) $(x + 2y - 5) + 2(3x - y - 1) = 7x - 7$ なので、目標 $x - 1 = 0$ は合計を 7 で割った値になります。 (b) 目標は $(a - 1)^2 - 4 = 0$ です。 $a - b - 1 = 0$ 掛ける $a - 1 + b$ から $(a - 1)^2 - b^2$ が得られ、$b^2 - 4$ が 2 番目の仮説です。

```lean
example (x y : ℝ) (h1 : x + 2 * y = 5) (h2 : 3 * x - y = 1) : x = 1 := by
  linear_combination (h1 + 2 * h2) / 7
example (a b : ℝ) (h1 : a = b + 1) (h2 : b ^ 2 = 4) : a ^ 2 - 2 * a + 1 = 4 := by
  linear_combination (a - 1 + b) * h1 + h2
```
:::

::: solution exr:auto-casts
```lean
example (n : ℕ) : ((n * (n + 1) : ℕ) : ℝ) = (n : ℝ) ^ 2 + n := by push_cast; ring
example (n : ℕ) (h : 1 ≤ n) : ((n - 1 : ℕ) : ℤ) = (n : ℤ) - 1 := by push_cast [h]; ring
example (n : ℕ) (h : 1 ≤ n) : ((n - 1 : ℕ) : ℤ) = (n : ℤ) - 1 := by omega
example : ¬ ∀ n : ℕ, ((n - 1 : ℕ) : ℤ) = (n : ℤ) - 1 := by
  intro h
  have h0 := h 0
  norm_num at h0
example (n : ℕ) (h : ((n : ℝ) - 1) ^ 2 = 0) : n = 1 := by
  have : (n : ℝ) = 1 := by nlinarith [sq_nonneg ((n : ℝ) - 1)]
  exact_mod_cast this
```

(c)の場合、$n = 0$は`ℕ`で$0 - 1 = 0$となるので、左側は$0$、右側は$-1$となります。 (d) では、`nlinarith` は 2 つの不等式から `ℝ` に関する方程式を証明し、`exact_mod_cast` はキャストを削除します。
:::

::: solution exr:auto-gcongr
```lean
example (x y : ℝ) (hx : 0 ≤ x) (h : x ≤ y) : x ^ 3 + 1 ≤ y ^ 3 + 1 := by gcongr
example (b c : ℝ) (hb : 0 < b) (h : b ≤ c) : 1 / c ≤ 1 / b := by gcongr
example (x y : ℝ) (h : x ≤ y) : Real.exp x ≤ Real.exp y := by gcongr
```

`hb` がなければ、`gcongr` はゴール `0 < b` から離れます。このステートメントは false です。$b = -1$ および $c = 1$ の場合は、$1 \le -1$ と表示されます。
:::

::: solution exr:auto-congruence-by-hand
$f$ 回適用された $k$ 回分の $f^k(a)$ を書き込みます。最初の仮説と合同により、$f^5(a) = f^2(f^3(a)) = f^2(a)$ となるため、2 番目の仮説は $f^2(a) = a$ になります。次に $f^3(a) = f(f^2(a)) = f(a)$、最初の仮説により $f(a) = a$ が得られます。

```lean
example (f : ℕ → ℕ) (a : ℕ) (h1 : f (f (f a)) = a)
    (h2 : f (f (f (f (f a)))) = a) : f a = a := by grind
example (f : ℕ → ℕ) (a : ℕ) (h1 : f (f (f a)) = a)
    (h2 : f (f (f (f (f a)))) = a) : f a = a := by
  have h3 : f (f a) = a := by rw [h1] at h2; exact h2
  rw [h3] at h1; exact h1
```

最初の `rw` は、`h2` の内部 `f (f (f a))` を `a` に置き換え、2 つ目は、`h1` の内部 `f (f a)` を `a` に置き換えます。
:::

::: solution exr:auto-farkas-two
(a) $1 \cdot (3 - 2x) + 2 \cdot (x - 1) = 1$ なので、$3 - 2x \le 0$ と $x - 1 \le 0$ の 2 倍の合計は $1 \le 0$ です。 (b) $4 - x - y \le 0$、$x - y \le 0$、$y - 1 \le 0$ の係数 $1, 1, 2$ を使用すると、合計は $2 \le 0$ になります。 (c) 上限は $y \le 1$、下限は $y \ge 4 - x$ および $y \ge x$ です。 2 つのペアは $4 - x \le 1$ と $x \le 1$、つまり $x \ge 3$ と $x \le 1$ になります。 $x$ を消去すると、$3 \le 1$ になります。この消去によって収集される乗数は、やはり $1, 1, 2$ です。

```lean
example (x : ℝ) (h1 : 2 * x ≥ 3) (h2 : x ≤ 1) : False := by linarith
example (x y : ℝ) (h1 : x + y ≥ 4) (h2 : x - y ≤ 0) (h3 : y ≤ 1) : False := by linarith
```
:::

::: solution exr:auto-simp-loop
`add_comm` は変数を並べ替えるだけであり、`simp` は結果が項の固定順序で小さい場合にのみそのような補題を使用します。したがって、`b + a` を `a + b` またはその逆に書き換えますが、元に戻すことはできません。 `F4.f_eq` と `F4.g_eq` は順列ではありません。これらは関数を変更し、どちらの結果も同じ大きさになるため、`simp` は毎回それらを使用します。一方向を維持し、もう一方の関数を展開します。

```lean
example (a b : ℕ) : a + b = b + a := by simp [add_comm]

def F4.f (n : ℕ) : ℕ := n
def F4.g (n : ℕ) : ℕ := n
theorem F4.f_eq (n : ℕ) : F4.f n = F4.g n := rfl

example (n : ℕ) : F4.f n = n := by simp [F4.f_eq, F4.g]
```
:::

::: solution exr:auto-omega-linarith
`omega` は 3 つの目標すべてを証明しています。 `linarith` は、仮説 $b \le a$ があっても (a) と (b) で失敗します。その場合、`a - b` はアトムであり、$a$ および $b$ とは関係のない新しい変数です。 `omega` は、`ℕ` の減算ルールを知っています。つまり、$a - b$ が通常の差である $b \le a$ の場合と、$a - b = 0$ である $a < b$ の場合に分割されます。 `ℝ` を超えて、`linarith` は $(a - b) + b = a$ を一度に証明します。 (b) の補題は `Nat.sub_add_cancel` です。

```lean
example (a b : ℕ) : a ≤ a - b + b := by omega
example (a b : ℕ) (h : b ≤ a) : a - b + b = a := by omega
example (a b : ℕ) : a - (a - b) = min a b := by omega
example (a b : ℝ) : a - b + b = a := by linarith
example (a b : ℕ) (h : b ≤ a) : a - b + b = a := Nat.sub_add_cancel h
```
:::

::: solution exr:auto-ringnf-compute
パッケージのテストの関数 `counts` は、変数 $a, b, c, d$ を使用してべき乗を計算し、テスト `TestCounts` はその結果を出力します。

```go file=examples/F4/ringnf/ringnf_test.go region=count
// counts returns the number of monomials and the sum of the coefficients
// of the normal form of (x1 + ... + xk)^n, with the variables a, b, c, d.
func counts(k, n int) (int, *big.Int) {
    vars := []string{"a", "b", "c", "d"}
    sum := variable(vars[0])
    for _, v := range vars[1:k] {
        sum = Add(sum, variable(v))
    }
    p := Pow(sum, n)
    total := new(big.Int)
    for _, c := range p {
        total.Add(total, c)
    }
    return len(p), total
}
```

$k = 3$ の場合、カウント $3, 6, 10, 15, 21, 28$ と合計 $3, 9, 27, 81, 243, 729$ が出力されます。 $k = 4$ の場合、カウントは $4, 10, 20, 35, 56, 84$、合計は $4^n$ になります。単項式の数は $\binom{n + k - 1}{k - 1}$ で、係数の合計は $k^n$ です。

$k$ 変数の次数 $n$ の単項式は、指数 $e_1 + \dots + e_k = n$ と $e_i \ge 0$ のリストです。 $n$ 個のスターと $k - 1$ 個のバーを連続して書きます。最初のバーの前の星は $e_1$ を示し、最初の 2 つのバーの間の星は $e_2$ を示します。これは全単射であり、そのような行が $\binom{n + k - 1}{k - 1}$ あります。合計の場合、各変数を $1$ に等しくします。累乗は $k^n$ になり、各単項式はその係数になります。

$(a + b + c)^n$ の場合、カウントは $(n + 1)(n + 2)/2$ で、$n = 2$ と $n = 16$ の間で 6 から 153 まで増加し、係数は $3^n$ のように増加します。 `ring` は両側の標準形式を構築するため、両方の時間はカウントよりも早く増加します。@fig:auto-timing では、約 70 倍に増加します。
:::

::: solution exr:auto-fm-compute
テスト `TestPugh` は、各境界を `Ineq` として書き込み、システムを解き、$y$ を削除し、影の近くの整数点を検索します。

```go file=examples/F4/fm/fm_test.go region=pugh
sys := []Ineq{
    ineq(false, -27, -11, -13), // 27 <= 11x + 13y
    ineq(false, 45, 11, 13),    // 11x + 13y <= 45
    ineq(false, 10, -7, 9),     // -10 <= 7x - 9y
    ineq(false, 4, 7, -9),      // 7x - 9y <= 4
}
x, _ := Solve(sys, 2)
t.Logf("rational solution %v", x)
// eliminate y and print the inequalities without y
rows := make([]row, len(sys))
for i, q := range sys {
    rows[i] = row{Ineq: q}
}
for _, r := range eliminate(rows, 1) {
    t.Logf("%v x <= %v", r.A[0], r.B)
}
// search the integer points with x in [0, 3] and y in [-5, 5]
found := 0
for i := int64(0); i <= 3; i++ {
    for j := int64(-5); j <= 5; j++ {
        if Satisfies(sys, []*big.Rat{rat(i), rat(j)}) {
            found++
        }
    }
}
t.Logf("integer solutions: %d", found)
```

```text
rational solution [3/2 3/2]
0/1 x <= 234/1
190/1 x <= 457/1
-190/1 x <= -113/1
0/1 x <= 126/1
integer solutions: 0
```

したがって、有理解は $113/190 \le x \le 457/190$、およそ $0.59 \le x \le 2.41$ になります。この間隔の整数は、$1$ と $2$ です。 $x = 1$ の場合、$y$ の境界は $16/13 \le y \le 17/9$、約 $1.23$ ～ $1.89$ であり、$x = 2$ の場合、それらは $10/9 \le y \le 23/13$、約 $1.11$ ～ $1.77$ です。どちらの間隔も整数を保持しないため、システムには整数の解がありません。 `linarith` は順序付けされたフィールドに対して機能し、Farkas の補題により、証明書は合理的な解決策がない場合にのみ存在します。ここでは $(3/2, 3/2)$ が 1 であるため、証明書は存在しません。
:::

::: solution exr:auto-nlinarith-hints
(a) $((a + b)/2)^2 - ab = (a - b)^2/4$。 (b) $a^2 + b^2 + c^2 - ab - bc - ca = \frac{1}{2}((a - b)^2 + (b - c)^2 + (c - a)^2)$。 (c) $a^3 + b^3 - a^2 b - a b^2 = (a + b)(a - b)^2$、2 つの非負の因子の積。ヒントがないと、`nlinarith` は (b) で失敗します。

```lean
example (a b : ℝ) : a * b ≤ ((a + b) / 2) ^ 2 := by nlinarith [sq_nonneg (a - b)]
example (a b c : ℝ) : a * b + b * c + c * a ≤ a ^ 2 + b ^ 2 + c ^ 2 := by
  nlinarith [sq_nonneg (a - b), sq_nonneg (b - c), sq_nonneg (c - a)]
example (a b : ℝ) (ha : 0 ≤ a) (hb : 0 ≤ b) : a ^ 3 + b ^ 3 ≥ a ^ 2 * b + a * b ^ 2 := by
  nlinarith [mul_nonneg (add_nonneg ha hb) (sq_nonneg (a - b))]
```
:::

::: solution exr:auto-aesop-rule
`F4.Od` のルールがないと、`aesop` はすぐに失敗します。

```text
error: Tactic `aesop` failed, made no progress
Initial goal:
  ⊢ F4.Od 5
```

この句を使用すると、目標が証明され、`aesop?` は手順を出力します。

```lean
inductive F4.Od : ℕ → Prop
  | one : F4.Od 1
  | step (n : ℕ) : F4.Od n → F4.Od (n + 2)

example : F4.Od 5 := by aesop (add safe constructors F4.Od)
example : F4.Od 5 := by
  apply F4.Od.step
  apply F4.Od.step
  apply F4.Od.one
```

ルールが証明可能な目標を証明できない目標に変えない場合、そのルールは安全です。コンストラクター `step` はゴール `F4.Od (n + 2)` にのみ適用され、`F4.Od n` から残ります。 `F4.Od (n + 2)` が証明可能な場合、その証明は `step` で終わる必要があります。`one` は `F4.Od 1` のみを証明するため、`F4.Od n` も証明可能です。コンストラクター `one` にはゴールがありません。
:::

::: solution exr:auto-omega-shadows
演習の表記では、システムには $y$、$27 - 11x \le 13y$、$7x - 4 \le 9y$ の 2 つの下限と、$13y \le 45 - 11x$ と $9y \le 7x + 10$ の 2 つの上限があります。 4 つのペアは次のようになります。

|ペア |本当の影 |暗い影 |
| --- | --- | --- |
| $27 - 11x \le 13 y$、$13 y \le 45 - 11x$ | | |
| $27 - 11x \le 13 y$、$9 y \le 7x + 10$ | | |
| $7x - 4 \le 9 y$、$13 y \le 45 - 11x$ | | |
| $7x - 4 \le 9 y$、$9 y \le 7x + 10$ | | |

本当の影は $113/190 \le x \le 457/190$ で、整数 1 と 2 が含まれます。暗い影は $209/190 \le x \le 361/190$ で、約 $1.1$ ～ $1.9$ で、整数は含まれません。暗い影の整数点は解が存在することを証明し、空の実影は解が存在しないことを証明します。ここではどちらも当てはまらないため、オメガ テストは灰色の影を検索する必要があります。つまり、それぞれが $y$ の方程式を持ち、正確に解決できる小さな問題の有限セットです。ドキュメントに記載されているように、ピンのLeanの `omega` には暗い影も灰色の影もありません。実際の影には矛盾が見つからないため、考えられる反例を報告します。
:::

::: solution exr:auto-grind-congruence
用語は $a, f(a), f^2(a), f^3(a), f^4(a), f^5(a)$ で、最初はそれぞれが独自のクラスにあります。

1. 仮説 $f^3(a) = a$ は $\{a, f^3(a)\}$ をマージします。
2. 合同: $f^3(a)$ と $a$ は 1 つのクラスにあるため、$f^4(a)$ と $f(a)$ も同様です: $\{f(a), f^4(a)\}$。
3. 合同: $f^4(a)$ と $f(a)$ は 1 つのクラスにあるため、$f^5(a)$ と $f^2(a)$ も同様です: $\{f^2(a), f^5(a)\}$。
4. 仮説 $f^5(a) = a$ は $\{a, f^2(a), f^3(a), f^5(a)\}$ をマージします。
5. 合同: $f^2(a)$ と $a$ は 1 つのクラスにあるため、$f^3(a)$ と $f(a)$ も同様です。 6 学期すべてが 1 つのクラスになったので、$f(a) = a$ になります。

健全性: 仮説と 4 つの規則によって、1 つのクラスの任意の 2 つの項が等しいことをステップ上の帰納法によって証明します。開始時に各クラスには 1 つの用語があり、再帰性により $t = t$ が成り立ちます。仮説 $s = t$ によるマージは、$s$ のクラスと $t$ のクラスを結合します。 1 番目の $u$ と 2 番目の $v$ の場合、帰納法により $u = s$ と $t = v$ が成り立ち、推移性により $u = v$ が続きます。合同によるマージは、$f(s)$ と $f(t)$ のクラスを結合します。ここで、$s = t$ は帰納法によって成立します。合同により $f(s) = f(t)$ が得られ、残りは以前と同じです。対称性は方程式を反対方向に導きます。
:::
