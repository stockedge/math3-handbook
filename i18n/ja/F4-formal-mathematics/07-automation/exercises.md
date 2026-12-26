---
title: 演習
---

::: exercise exr:auto-one-tactic {level=1 lean=true}
この章の 1 つの戦術で各目標を証明してください。それぞれについて、どの戦術を選択したか、そしてその理由を述べてください。

```text
example (x : ℝ) : (x + 1) ^ 2 = x ^ 2 + 2 * x + 1 := sorry
example : (7 : ℝ) / 2 - 1 / 2 = 3 := sorry
example (n : ℕ) (h : n % 4 = 3) : n % 2 = 1 := sorry
example (x y z : ℝ) (h1 : x < y) (h2 : y < z) : x < z + 1 := sorry
example (x : ℝ) : 0 < Real.exp x + x ^ 2 := sorry
example (p q : Prop) : p ∧ q → q ∧ p := sorry
example : Continuous (fun x : ℝ => Real.exp x * x) := sorry
example : Nat.Prime 101 := sorry
example (x : ℝ) (hx : x ≠ 0) : 1 / x * x = 1 := sorry
example (a b c : ℝ) (h : a ≤ b) : a + c ≤ b + c := sorry
```
:::

::: exercise exr:auto-simp-question {level=1 lean=true}
これらの目標に対して `simp?` を実行する前に、どの補題が出力されるかを推測してください。次に、実行して比較します。変数は自然数で、`xs` は自然数のリスト、`s` は集合です。

```text
example (xs : List ℕ) : xs ++ [] = xs := by simp?
example (a : ℕ) : (a * 1 + 0) ^ 1 = a := by simp?
example (n : ℕ) : 0 < n + 1 := by simp?
example {α : Type*} (s : Set α) : s ∩ s = s := by simp?
example (a b : ℕ) : ¬ (a ≠ b) ↔ a = b := by simp?
```
:::

::: exercise exr:auto-which-tactic {level=2 lean=true}
それぞれの目標について、`ring`、`linarith`、`omega`、`positivity` のどれがそれを証明しているかを、それぞれの答えの理由とともに述べてください。次に、Lean で答えを確認します。どれも証明できない目標に対しては、それを証明する戦術を見つけてください。

```text
(a b : ℝ) : (a + b) ^ 2 = a ^ 2 + 2 * a * b + b ^ 2
(x y : ℝ) (h : x ≤ y) : 2 * x ≤ x + y
(n : ℕ) : n - 3 ≤ n
(x y : ℝ) : 0 ≤ x ^ 2 + y ^ 2
(n : ℤ) : n % 2 = 0 ∨ n % 2 = 1
(x : ℤ) (h : x < 3) : x ≤ 2
(n : ℕ) : 0 < 2 ^ n
(a : ℝ) : a / 2 + a / 2 = a
(x : ℝ) : 0 ≤ x ^ 2 - 2 * x + 1
(n : ℕ) : n * 0 + 5 = 5
```
:::

::: exercise exr:auto-simp-lemma {level=2 lean=true}
`F4.triple (n : ℕ) : ℕ := 3 * n` を定義します。補題 `F4.triple_add` と `F4.triple (a + b) = F4.triple a + F4.triple b` を述べて証明し、それに `@[simp]` のタグを付けます。次に、`F4.triple (a + b + c) = F4.triple a + F4.triple b + F4.triple c` を `simp` で証明し、`simp?` が出力する行を読み取ります。補題のこの方向が `simp` にとって正しいのはなぜですか?また、同じ単純セットの他の方向では何が問題になるのでしょうか?
:::

::: exercise exr:auto-linear-combination {level=2 lean=true}
係数を見つけて、`linear_combination` で各目標を証明します。 (a) $x + 2y = 5$ と $3x - y = 1$ から、$x = 1$ を証明します。 (b) $a = b + 1$ と $b^2 = 4$ から、$a^2 - 2a + 1 = 4$ を証明します。 (b) では、係数は数値ではありません。
:::

::: exercise exr:auto-casts {level=2 lean=true}
`n : ℕ` の各ステートメントを証明します。 (a) `((n * (n + 1) : ℕ) : ℝ) = (n : ℝ) ^ 2 + n`。 (b) `((n - 1 : ℕ) : ℤ) = (n : ℤ) - 1` と仮説 `1 ≤ n`、1 回は `push_cast` で、もう 1 回は `omega` です。 (c) 仮説がなければ (b) が偽であることを示します。 (d) `h : ((n : ℝ) - 1) ^ 2 = 0` から `n = 1` を証明します。
:::

::: exercise exr:auto-gcongr {level=2 lean=true}
`gcongr` で証明します: (a) $0 \le x$ および $x \le y$ からの $x^3 + 1 \le y^3 + 1$。 (b) $0 < b$ および $b \le c$ からの $1/c \le 1/b$。 (c) $x \le y$ からの $e^x \le e^y$。 (b) では、仮説 $0 < b$ を削除し、`gcongr` が残す目標を読み取ります。それがなくてもそのステートメントは真実ですか?
:::

::: exercise exr:auto-congruence-by-hand {level=2 lean=true}
$f : \mathbb{N} \to \mathbb{N}$ を $f(f(f(a))) = a$ および $f(f(f(f(f(a))))) = a$ とします。等しい引数が等しい値を与えるというルールのみを使用して、$f(a) = a$ を紙上で証明してください。次に、`grind` で証明し、さらに 2 回の書き換えで証明します。
:::

::: exercise exr:auto-farkas-two {level=3 lean=true}
(a) $2x \ge 3$ と $x \le 1$ から、$c \le 0$ と $c > 0$ との矛盾を与える非負の係数を求めます。 (b) Do the same for $x + y \ge 4$, $x - y \le 0$ and $y \le 1$. (c) フーリエとモツキンの方法により、系 (b) から $y$ を手動で消去し、$x$ の矛盾を確認します。 (a)と(b)を`linarith`で確認してください。
:::

::: exercise exr:auto-simp-loop {level=3 lean=true}
補題 `add_comm` は `a + b` を `b + a` に書き換えるため、`simp [add_comm]` ループが発生するように見えます。自然数に対して `simp [add_comm]` が `a + b = b + a` を証明することを確認し、なぜ停止するかを説明します。次に、これがセクション 7.1 の `F4.f_eq` と `F4.g_eq` で役に立たない理由を説明し、`simp` とループしない一連の補題を使用して `F4.f n = n` を証明します。
:::

::: exercise exr:auto-omega-linarith {level=3 lean=true}
自然数 $a, b$ の各目標で `omega` と `linarith` の両方を試してください: (a) $a \le (a - b) + b$; (b) $(a - b) + b = a$ と仮説 $b \le a$。 (c) $a - (a - b) = \min(a, b)$。自然数の引き算について各戦術が知っていることから結果を説明してください。 (b) を 1 ステップで証明する Mathlib の補題はどれですか?
:::

::: exercise exr:auto-ringnf-compute {level=3 compute=true}
7.3 節のプログラム `examples/F4/ringnf` を使用して、$1 \le k \le 4$ と $1 \le n \le 6$ の単項式の数と $(x_1 + \dots + x_k)^n$ の正規形の係数の合計を計算します。公式を推測し、証明してください。 What do they say about the time of `ring` on $(a + b + c)^n$ in @fig:auto-timing?
:::

::: exercise exr:auto-fm-compute {level=3 compute=true}
セクション 7.6 のシステム: $27 \le 11x + 13y \le 45$ および $-10 \le 7x - 9y \le 4$ を考えてみましょう。フーリエとモツキンの方法、プログラム `examples/F4/fm` または手動で $y$ を消去し、有理解となる $x$ の区間を見つけます。次に、この間隔内の各整数 $x$ を調べて、整数 $y$ を確認します。これは何を示していますか?なぜ `linarith` がそれを見つけられないのでしょうか?
:::

::: exercise exr:auto-nlinarith-hints {level=3 lean=true}
`nlinarith` を使用して、実数の各不等式をできるだけ少ないヒントで証明します。各ヒントの背後にある正体を書きます。 (a) $ab \le ((a + b)/2)^2$。 (b) $ab + bc + ca \le a^2 + b^2 + c^2$。 (c) $a, b \ge 0$ の場合は $a^3 + b^3 \ge a^2 b + a b^2$。 (b) がヒントなしで失敗することを確認します。
:::

::: exercise exr:auto-aesop-rule {level=3 lean=true}
奇数を帰納述語として定義します。

```lean
inductive F4.Od : ℕ → Prop
  | one : F4.Od 1
  | step (n : ℕ) : F4.Od n → F4.Od (n + 2)
```

`aesop` が `F4.Od 5` を証明しないことを示し、そのメッセージを読みます。 `(add safe constructors F4.Od)` 句で成功させ、`aesop?` が出力するスクリプトを読み取ります。この述語のコンストラクターが安全なルールであるのはなぜですか?
:::

::: exercise exr:auto-omega-shadows {level=4 source=pugh1991}
Pugh の論文で暗い影と灰色の影の説明を読んでください。下限 $l \le a y$ と上限 $b y \le u$ と $a, b > 0$ の場合、実際の影は不等式 $b l \le a u$ を持ち、暗い影は $a u - b l \ge (a - 1)(b - 1)$ を持ちます。 @exr:auto-fm-compute のシステムの両方のシャドウを計算します。なぜこのシステムに灰色の影が必要なのか、また、この本のピンにある Lean の `omega` が灰色の影で失敗する理由を説明してください。
:::

::: exercise exr:auto-grind-congruence {level=4 source=nelson1980}
Nelson と Oppen の合同閉包のアルゴリズムを読んでください。 @exr:auto-congruence-by-hand で手動で実行します。用語をリストし、用語ごとに 1 つのクラスから開始し、マージするたびにクラスを書き込みます。次に、アルゴリズムが健全であることを証明します。つまり、1 つのクラスの 2 つの項の間の各方程式は、再帰性、対称性、推移性、および合同性によって仮説から導き出されます。
:::
