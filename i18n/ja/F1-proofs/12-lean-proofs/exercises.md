---
title: 演習
---

::: exercise exr:lp-find-goal {level=1}
それぞれの主張について、「Let ... then ...」の形式で目標を書き、それに適合する証明方法の名前を付け、証明の最初と最後の文を書きます。

1. すべての整数 $a$ および $b$ について、$a \mid b$ の場合は $a^2 \mid b^2$。
2. 関数 $f : \mathbb{R} \to \mathbb{R}$、$f(x) = 3x - 7$ は全単射です。
3. $n \geq 1$、$1 + 3 + \dots + (2n - 1) = n^2$ごとに。
4. 最大の偶数はありません。
:::

::: exercise exr:lp-find-fault {level=1}
それぞれの証明には欠点があります。障害のある行を見つけて、@sec:common-faults の言葉で障害に名前を付け、その主張が正しいかどうかを言います。

1. 主張: $n^2$ が奇数であれば、$n$ も奇数です。 「証明: $n$ を奇数、$n = 2k + 1$ とします。そうすると、$n^2 = 4k^2 + 4k + 1$ は奇数になります。」
2. クレーム: すべてのセット $A$、$B$、$C$、$A \cup B = A \cup C$ の場合は $B = C$。 「証明: 両側から $A$ を削除します。」
3. 主張: $x^2 - 5x + 6 = 0$ には解決策 2 と 3 があり、それ以外はありません。 「証明: $x^2 - 5x + 6 = (x - 2)(x - 3)$。$x - 2$ で割ると $x = 3$ が得られ、$x - 3$ で割ると $x = 2$ が得られます。」
4. 主張: 各実数 $x > 0$ に対して、$y < x$ を伴う実数 $y > 0$ が存在するため、最小の正の実数が存在します。 「証明: $x > 0$ と $y = x / 2$ とします。」
:::

::: exercise exr:lp-words {level=1}
以下の証明を @sec:writing-proofs の言葉で書き換えてください。各文に 1 つの主張、各ステップの理由が含まれ、言葉の代わりに記号は使用されません。 「$m$ 奇数 $\Rightarrow$ $m = 2k+1$、$n$ 奇数 $\Rightarrow$ $n = 2k+1$、$m + n = 4k + 2 = 2(2k+1)$ $\therefore$ 偶数」次に、その中の 2 番目の欠点を見つけます。それは言葉に関するものではありません。
:::

::: exercise exr:lp-lean-odd-square {level=1 lean=true}
奇数の整数の二乗が奇数であることの証明を完了してください。 Mathlib は `Odd n` を「`n = 2 * k + 1` を持つ `k` がある」と書き込みます。

```lean
example (n : ℤ) (h : Odd n) : Odd (n ^ 2) := by
  rcases h with ⟨k, hk⟩
  use sorry
  rw [hk]
  ring
```

まず証人を紙で見つけてください。
:::

::: exercise exr:lp-lean-subset-trans {level=1 lean=true}
Lean で、$A \subseteq B$ と $B \subseteq C$ が $A \subseteq C$ を与えることを証明します。まず証明を紙に書いてから、`intro` と `exact` を使用します。

```lean
example {α : Type} (A B C : Set α) (h1 : A ⊆ B) (h2 : B ⊆ C) : A ⊆ C := by
  sorry
```

ヒント: `h1` は、`x ∈ A` の証明を `x ∈ B` の証明にする関数です。
:::

::: exercise exr:lp-rewrite-proof {level=2}
これが証明の初稿です。 @sec:writing-proofsの順番で良い形に書き換えてください。

「主張: $\sqrt{3}$ は不合理です。$\sqrt3 \neq a/b$ が必要です。つまり、$3b^2 = a^2$、つまり $3 \mid a^2$、つまり $3 \mid a$ (素数)、つまり $a = 3c$、$3b^2 = 9c^2$、$b^2 = 3c^2$ 同じことなので、$3 \mid b$ ですが、最低条件です。完了です。」

どのステップで第 8 章または第 9 章のファクトが使用されているか、またどのファクトを使用しているかを言います。
:::

::: exercise exr:lp-converse-proof {level=2}
学生は、「すべての本当の $x$、$x^2 + 1 \geq 2x$」をチェーンで証明します。「$x^2 + 1 \geq 2x$、つまり $x^2 - 2x + 1 \geq 0$、つまり $(x - 1)^2 \geq 0$、真」。

1. 学生は何を証明しましたか?
2. 正しい証明を正しい順序で書きましょう。
3. 同じ形式で、真のステートメントで終わる同じ種類の連鎖を持ち、その主張が偽である主張を見つけます。
:::

::: exercise exr:lp-lean-dvd-trans {level=2 lean=true}
@ex:lp-dvd-trans の証明を変更して、すべての整数 $a$、$b$、および $c$ について、$a \mid b$ の場合は $a \mid bc$ を証明するようにします。

```lean
example (a b c : ℤ) (h : a ∣ b) : a ∣ b * c := by
  sorry
```

`use` でどの証言をしますか?
:::

::: exercise exr:lp-lean-decide-omega {level=2 lean=true}
各ステートメントについて、`decide`、`omega`、またはそのどちらも証明されないかを判断し、Leanで答えをテストします。

1. `∀ n < 10, n ^ 2 % 3 ≠ 2`
2. `∀ n : ℕ, n % 6 = 5 → n % 3 = 2`
3. `∀ n : ℕ, n ^ 2 % 3 ≠ 2`
4. `(2 : ℕ) ^ 10 = 1024`

どちらも証明できない陳述については、紙に書いて証明してください。
:::

::: exercise exr:lp-lean-fix-statement {level=2 lean=true}
以下の各Leanステートメントは、そのコメントが何を言っているかを示していません。理由を述べて修正してください。

```lean
-- n - 2 + 2 = n for each natural number n
theorem s1 (n : ℕ) : n - 2 + 2 = n := sorry
-- the square of each real number is at least 0, and 0 only for 0
theorem s2 (x : ℝ) : 0 ≤ x ^ 2 := sorry
-- there are infinitely many even numbers
theorem s3 : ∃ n : ℕ, Even n := sorry
-- a / b * b = a for rational numbers
theorem s4 (a b : ℚ) : a / b * b = a := sorry
```
:::

::: exercise exr:lp-formalize-three {level=3 lean=true}
各ステートメントをLeanで記述し、それを証明します。

1. 各自然数 $n$、$3 \mid n^3 + 2n$ について。第 7 章と同様に帰納法を使用します。
2. 各自然数 $n$、$n^2 \bmod 3 \neq 2$ について。 @thm:division-algorithm と同様に、$n$ の残りの 3 つのケースを使用します。
3. すべての整数 $d$、$a$、$b$、$u$、$v$ の場合、$d \mid a$ と $d \mid b$ の場合は、$d \mid ua + vb$。 @prop:divides-rulesのパート3です。

まずそれぞれの証明を紙に書き、それから 2 つを比較します。
:::

::: exercise exr:lp-intent {level=3}
それぞれのステートメントについて、それが言葉で何を言っているのか、そしてその名前が示しているとおりであるかどうかを調べます。そうでない場合は、より良いステートメントを作成してください。

1. `theorem sqrt_two_irrational : ¬ ∃ q : ℚ, q = 2 * q`
2. `theorem cantor (f : ℕ → Set ℕ) : ∃ A : Set ℕ, A = A`
3. `theorem pigeonhole (f : Fin 5 → Fin 4) : ∃ i j, f i = f j`
4. `theorem div_cancel (a b : ℕ) : a * b / b = a`
:::

::: exercise exr:lp-find-lemmas {level=3 lean=true}
`exact?`、`#check`、またはドキュメントを使用してこれらのファクトの Mathlib 名を見つけ、それぞれを `#check` でテストします。

1. 自然数の場合 $a \mid b$ と $b \mid a$ の場合は、$a = b$ になります。
2. 整数の場合は、$\gcd(a, b) \mid a$。
3. 2 つの正の実数の積は正です。
4. 各自然数 $n \geq 2$ には素数があります。
5. $f$ と $g$ が単射であれば、$g \circ f$ も単射です。
:::

::: exercise exr:lp-infinitely-many-primes {level=4 lean=true source=joyce1996b}
`Nat.exists_infinite_primes` と `Nat.infinite_setOf_prime` を除いて、素数が無限に存在することを Lean で証明します。 @ex:lp-euclid の形式で Euclid (*Elements*、Book IX、Proposition 20) に従ってください。

1. 各 `n` について `∃ p, n < p ∧ p.Prime` を証明します。 `p` を最小素因数 `(n.factorial + 1).minFac` とします。 `Nat.minFac_prime`、`Nat.minFac_dvd`、`Nat.dvd_factorial`、`Nat.dvd_add_right`、`Nat.dvd_one` を使用できます。
2. 集合 `{p : ℕ | p.Prime}` が無限であることを証明します。上限のない自然数の集合が無限であることを示す `Set.infinite_of_not_bddAbove` を使用します。
:::

::: exercise exr:lp-my-prime {level=4 lean=true}
条件 $2 \leq p$ を追加して、@sec:what-lean-checks の定義 `MyPrime` を修正し、新しい定義が Mathlib の定義と一致することを証明します。

```lean
def MyPrime' (p : ℕ) : Prop := 2 ≤ p ∧ ∀ d, d ∣ p → d = 1 ∨ d = p

example (p : ℕ) : MyPrime' p ↔ p.Prime := by
  sorry
```

補題 `Nat.prime_def` を見つけて、最初にそのステートメントを読みます。次に、`MyPrime` と `MyPrime'` が $p = 1$ でのみ異なることを Lean で述べて証明します。
:::

## それについて話してください

- 前の章の証明を見てみましょう。 1 人がそれを 1 行ずつ声に出して読み、もう 1 人が各行の後になぜそれが成り立つのかを言います。それから交換します。
- 各人は、@sec:common-faults から 1 つの欠点を含む間違った証明を書きます。交換して、相手の欠点を見つけてください。
- あなたにとって、証明を紙に書くのと、あなたが理解している証明をLeanに受け入れさせるのはどちらが難しいですか?なぜ？
- Leanは証明をチェックしますが、ステートメントはチェックしません。Lean ライブラリのステートメントは誰がどのようにチェックするのでしょうか?
