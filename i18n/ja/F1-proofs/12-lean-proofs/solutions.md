---
title: ソリューション
---

## 小切手の答え

::: answer chk:lp-read
1. すべての $f \colon A \to B$ および $g \colon B \to C$: $\forall y \in B \; \exists x \in A \; f(x) = y$ および $\forall z \in C \; \exists y \in B \; g(y) = z$ の場合は、$\forall z \in C \; \exists x \in A \; g(f(x)) = z$。
2. 「$p \leq n$」で開始するとします。 「素数には不可能です」で終わり、「したがって、$p > n$」でそれが証明されたことを述べます。
3. $m = 6! + 1 = 721 = 7 \cdot 103$。最小の素約数は $p = 7 > 6$ です。証明は$p = 103$でも同様に機能します。
:::

::: answer chk:lp-write
1. 「$n$ を奇数とします。次に、ある整数 $k$ に対して $n = 2k + 1$ とします。したがって、$n^2 = 4k^2 + 4k + 1 = 2(2k^2 + 2k) + 1$、そして $2k^2 + 2k$ は整数なので、$n^2$ は奇数になります。」
2. 「仮定します」（「矛盾があるため」を伴う）はそれを開き、「これは矛盾します」はそれを閉じます。
3. 3 番目の文: 「$f$ は全射法なので、$f(x) = y$ を持つ $x \in A$ があります。」
:::

::: answer chk:lp-faults
1. 逆に、「$n$ が偶数であれば、$n^2$ も偶数である」ことが証明されます。この主張には対偶が必要です。$n$ が奇数の場合、$n^2$ は奇数です。
2. 素数 2 は偶数です。この証明では、$2k$ の約数 2 が数値そのものになりうることを忘れています。
3. 1 つ目は true です。$\delta = \varepsilon / 2$ を取得します。 2 番目は false です。$\delta > 0$ ごとに、$\varepsilon = \delta$ の選択は失敗します。
:::

::: answer chk:lp-lean
1. 目標は `x ∈ A ∩ B` であり、そのコンテキストには `hA : x ∈ A` と `hB : x ∈ B` があります。
2. `rw [hk]` の後は、`b` がゴール `c = a * (k * l)` に表示されないため、何も変わりません。書き換えるものが見つからず、`rw` は失敗します。まず、`hl` が `b` をゴールに持ち込む必要があります。
3. `use 3`。
:::

::: answer chk:lp-find
1. `mul_comm`と`le_of_lt`。
2. そのステートメントは `Nat.succ_le_of_lt : n < m → n.succ ≤ m`: $n < m$ の場合は $n + 1 \leq m$ です。
3. 目標を変更します。より一般的なステートメントを証明するか、目標を `constructor` または `have` の部分に分割します。新しい目標を残す補題をリストする `apply?` を試してください。ドキュメント、Loogle、または LeanSearch をステートメントの形式で検索します。 Mathlib にそのような補題がない場合は、別の `theorem` として自分で証明してください。
:::

::: answer chk:lp-checks
1. いいえ。$n = 0$ の場合、`0 - 1` は `ℕ` の `0` であり、`0 < 0` は false です。正しい記述は `∀ n : ℕ, 0 < n → n - 1 < n` であり、`omega` が証明します。
2. たとえば、`theorem all_primes_odd : ∃ p : ℕ, p.Prime ∧ p % 2 = 1 := ⟨3, by norm_num⟩`。それぞれの素数が奇数であるということではなく、一部の素数が奇数であるということです。
3. 数値 1。数値 0 は受け入れられません。2 は 0 を除算し、2 は 1 でも 0 でもありません。
:::

## ソリューション

::: solution exr:lp-find-goal
1. $a, b \in \mathbb{Z}$を$a \mid b$にしましょう。次に$a^2 \mid b^2$。直接的な証拠です。最初の文: 「$a \mid b$ にして、$k \in \mathbb{Z}$ で $b = ak$ と言います。」最後の文: 「つまり、$b^2 = a^2 k^2$、そして $a^2 \mid b^2$」
2. $f(x) = 3x - 7$ にしましょう。したがって、$f$ は単射的かつ全射的です。 2 つの直接証明、または逆 $g(y) = (y + 7)/3$ による 1 つの証明。最初の文: 「$g(y) = (y + 7)/3$ が $f$ の逆であることを示します。」最後: 「つまり、$f$ には逆関数があり、$f$ には全単射があります。」
3. $n \geq 1$ にしましょう。続いて$1 + 3 + \dots + (2n - 1) = n^2$。 $n$ の誘導。 1 つ目: 「$n = 1$ から始まる $n$ で帰納法を使用します。」最後: 「帰納法により、式は各 $n \geq 1$ に当てはまります。」
4. すべての偶数 $n$ に対して、$m \geq n$ を伴う偶数 $m$ は存在しません。矛盾による証明。まず、「$m$ が最大の偶数であると仮定します。」最後: 「$m + 2$ は偶数で大きいため、これは $m$ の選択と矛盾します。」
:::

::: solution exr:lp-find-fault
1. この証明は、その逆、「$n$ が奇数の場合、$n^2$ は奇数」であることを証明します。この主張は真実です。「$n$ が偶数であれば、$n^2$ は偶数である」という対比には、直接的な証拠があります。
2. 「$A$ を削除する」は組合のルールではありません。 $\cup$ が $+$ であるかのようにキャンセルされます。この主張は誤りです。$A = \{1\}$、$B = \{1\}$、$C = \varnothing$ では $A \cup B = A \cup C = \{1\}$ になりますが、$B \neq C$ になります。
3. $x - 2$ で割ると $x \neq 2$ が想定され、$x - 3$ で割ると $x \neq 3$ が想定されます。その主張は真実です。正しい証明: 係数が 0 のとき、積は正確に 0 なので、$x = 2$ または $x = 3$ になります。
4. 量化子の順序が間違っています。証明では $\forall x > 0 \; \exists y > 0 \; y < x$ が示されており、これは真実です。最小の正の実数は与えられず、存在しません。同じ証明は、それぞれの正の数がより小さい値を持つことを示します。
:::

::: solution exr:lp-words
「$m$ と $n$ を奇数の整数とします。次に、いくつかの整数 $k$ と $l$ に対して $m = 2k + 1$ と $n = 2l + 1$ を置きます。したがって、$m + n = 2k + 2l + 2 = 2(k + l + 1)$ になります。$k + l + 1$ は整数なので、$m + n$ は偶数です。」 2 番目の誤りは、両方の番号の文字 $k$ であり、$m = n$ (@pit:pf-same-letter) の場合にのみ主張を証明します。
:::

::: solution exr:lp-lean-odd-square
書類上では $(2k + 1)^2 = 4k^2 + 4k + 1 = 2(2k^2 + 2k) + 1$ なので、証人は $2k^2 + 2k$ になります。

```lean
example (n : ℤ) (h : Odd n) : Odd (n ^ 2) := by
  rcases h with ⟨k, hk⟩
  use 2 * k ^ 2 + 2 * k
  rw [hk]
  ring
```
:::

::: solution exr:lp-lean-subset-trans
紙の上では、$x \in A$ とします。次に、$A \subseteq B$ 以降は $x \in B$、$B \subseteq C$ 以降は $x \in C$ となります。

```lean
example {α : Type} (A B C : Set α) (h1 : A ⊆ B) (h2 : B ⊆ C) : A ⊆ C := by
  intro x hx
  exact h2 (h1 hx)
```

ここで、`h1 hx` は `x ∈ B` の証明であり、`h2 (h1 hx)` は `x ∈ C` の証明です。
:::

::: solution exr:lp-rewrite-proof
*主張* $\sqrt3$ は不合理です。

*証明* 矛盾があるとして、$\sqrt3 = \frac{a}{b}$ と整数 $a$ および $b > 0$ があり、その分数が最小の項であると仮定します。次に、$a^2 = 3b^2$、つまり $3 \mid a^2$ です。 3 は素数なので、$3 \mid a$ となります。 $a = 3c$にしましょう。次に、$9c^2 = 3b^2$、つまり $b^2 = 3c^2$、そして同様に $3 \mid b$ となります。したがって、3 は $a$ と $b$ の両方を割りますが、これは最小項の選択と矛盾します。したがって、$\sqrt3$ は非合理的です。

「$3 \mid a^2$ は $3 \mid a$ を与える」というステップでは、積を割る素数が因数 (@thm:euclid-lemma) を割ることを使用します。これがなければ、@thm:division-algorithm のように、$a$ モジュロ 3 の 3 つの余りをチェックできます。つまり、3 の倍数ではない数値の 2 乗の余りは 1 になります。最低項の存在には、第 8 章の gcd が使用されます。
:::

::: solution exr:lp-converse-proof
1. 学生は、$x^2 + 1 \geq 2x$ なら $(x - 1)^2 \geq 0$ であることを証明しました。
2. *証明* $x \in \mathbb{R}$ とします。次に、平方は負ではないので、$(x - 1)^2 \geq 0$ となります。展開すると $x^2 - 2x + 1 \geq 0$ が得られ、$2x$ を追加すると $x^2 + 1 \geq 2x$ が得られます。
3. クレーム: 実際の $x$、$x = -x$ ごとに。チェーン: 「$x = -x$、つまり $x^2 = (-x)^2$、つまり $x^2 = x^2$、本当です。」各ステップは正しいですが、$x = 1$ の主張は誤りです。最初のステップを元に戻すことはできません。$a^2 = b^2$ は $a = b$ を与えません。両側に 0 を乗算するステップも同様に失敗します。
:::

::: solution exr:lp-lean-dvd-trans
紙の上では、$b = ak$ の場合は $bc = a(kc)$、つまり証人は $kc$ になります。

```lean
example (a b c : ℤ) (h : a ∣ b) : a ∣ b * c := by
  rcases h with ⟨k, hk⟩
  use k * c
  rw [hk]
  ring
```
:::

::: solution exr:lp-lean-decide-omega
1. `decide` はそれを証明しています。10 個のケースがあり、それぞれが計算です。
2. `omega` はそれを証明します。これは剰余のある線形算術であり、$n \bmod 6 = 5$ は $n = 6q + 5 = 3(2q + 1) + 2$ を与えます。
3. どちらでもない: `decide` は無限に多くのケースをチェックできません。また、`omega` は線形ではない $n^2$ を処理しません。紙の上では、$n$ の剰余は 0、1、または 2 の 3 を法として、$n^2$ の剰余は 0、1、または 1 になります。
4. `decide` は両側が計算されるため、それを証明します。 (`norm_num` も同様です。)
:::

::: solution exr:lp-lean-fix-statement
1. `s1` は、$n = 0$ および $n = 1$ では false であり、`n - 2` は 0 です。仮説 `(h : 2 ≤ n)` を追加します。 `omega` がそれを証明します。
2. `s2`は前半しか言ってない。 2 番目の `0 ≤ x ^ 2 ∧ (x ^ 2 = 0 ↔ x = 0)` を追加します。
3. `s3` は、偶数が 1 つ存在することを示しています。無限に多い: `∀ n : ℕ, ∃ m, n < m ∧ Even m`。
4. `s4` は、$b = 0$ (`a / 0 * 0 = 0`) に対して false です。仮説 `(hb : b ≠ 0)` を追加します。

修正されたステートメントと証明:

```lean
theorem s1 (n : ℕ) (h : 2 ≤ n) : n - 2 + 2 = n := by omega
theorem s2 (x : ℝ) : 0 ≤ x ^ 2 ∧ (x ^ 2 = 0 ↔ x = 0) := ⟨sq_nonneg x, by simp⟩
theorem s3 : ∀ n : ℕ, ∃ m, n < m ∧ Even m :=
  fun n => ⟨2 * n + 2, by omega, ⟨n + 1, by ring⟩⟩
theorem s4 (a b : ℚ) (hb : b ≠ 0) : a / b * b = a := by field_simp
```
:::

## ヒント

::: hint exr:lp-formalize-three
1. 紙の上では、$(k + 1)^3 + 2(k + 1) = (k^3 + 2k) + 3(k^2 + k + 1)$。 Lean では、`rcases ih with ⟨c, hc⟩` の後に `use c + k ^ 2 + k + 1` を使用し、この ID で書き換えます。これは、`ring` で証明されています。

```lean
theorem three_dvd (n : ℕ) : 3 ∣ n ^ 3 + 2 * n := by
  induction n with
  | zero => norm_num
  | succ k ih =>
    rcases ih with ⟨c, hc⟩
    use c + k ^ 2 + k + 1
    rw [show (k + 1) ^ 3 + 2 * (k + 1) = (k ^ 3 + 2 * k) + 3 * (k ^ 2 + k + 1) by ring, hc]
    ring
```

2. `omega` で 3 つの余りに分割し、`Nat.pow_mod` で簡略化します。

```lean
theorem sq_mod_three (n : ℕ) : n ^ 2 % 3 ≠ 2 := by
  rcases (by omega : n % 3 = 0 ∨ n % 3 = 1 ∨ n % 3 = 2) with h | h | h <;>
    simp [Nat.pow_mod, h]
```

記号 `<;>` は、3 つのゴールそれぞれに対して次の戦術を実行します。

3. 2 人の証人および `use u * k + v * l` による @ex:lp-dvd-trans の証明:

```lean
theorem dvd_lin (d a b u v : ℤ) (ha : d ∣ a) (hb : d ∣ b) : d ∣ u * a + v * b := by
  rcases ha with ⟨k, hk⟩
  rcases hb with ⟨l, hl⟩
  use u * k + v * l
  rw [hk, hl]
  ring
```
:::

::: hint exr:lp-intent
1. $q$ には $q = 2q$ がないということですが、これは誤り ($q = 0$) であり、$\sqrt2$ に関するものではありません。より良いもの: `Irrational (Real.sqrt 2)` または `¬ ∃ q : ℚ, q * q = 2`。
2. 各セット $A$ の $A = A$ は真実ですが、$f$ については何も述べていません。より良いもの: `∃ A : Set ℕ, ∀ n, f n ≠ A` または `¬ Function.Surjective f`。
3. $i = j$ も同様です。より良いもの: `∃ i j, i ≠ j ∧ f i = f j`。
4. $b = 0$ (`a * 0 / 0 = 0`) の場合は false です。より良い方法: `(hb : 0 < b)` を追加します。
:::

::: hint exr:lp-find-lemmas
`#check` が出力するステートメントを含む名前:

```text
@Nat.dvd_antisymm : ∀ {m n : ℕ}, m ∣ n → n ∣ m → m = n
Int.gcd_dvd_left : ∀ (a b : ℤ), ↑(a.gcd b) ∣ a
@mul_pos : ∀ {α : Type u_1} [inst : MulZeroClass α] {a b : α} [inst_1 : Preorder α]
  [PosMulStrictMono α], 0 < a → 0 < b → 0 < a * b
@Nat.exists_prime_and_dvd : ∀ {n : ℕ}, n ≠ 1 → ∃ p, Nat.Prime p ∧ p ∣ n
@Function.Injective.comp : ∀ {α : Sort u_1} {β : Sort u_2} {γ : Sort u_3} {g : β → γ}
  {f : α → β}, Function.Injective g → Function.Injective f → Function.Injective (g ∘ f)
```

パート 2 では、Mathlib の 2 つの整数の gcd は自然数であり、矢印 `↑` はそれを整数に変換します。パート 3 では、補題は各順序付けされたリングで成立するため、角括弧内に多くの引数があり、Leanはそれを自分で見つけます。パート 4 では、仮説は $n \neq 1$ ですが、これは $n \geq 2$ よりも弱いです。数値 0 には素数もあります。
:::

::: hint exr:lp-infinitely-many-primes
パート 1 は、@ex:lp-euclid を段階的に証明するものです。戦術 `by_contra h` は `h : ¬ n < p` を与え、`not_lt.mp h` はそれを `p ≤ n` に変換します。

```lean
theorem exists_prime_gt' (n : ℕ) : ∃ p, n < p ∧ p.Prime := by
  have hm : n.factorial + 1 ≠ 1 := by
    have := Nat.factorial_pos n
    omega
  have hp := Nat.minFac_prime hm
  refine ⟨(n.factorial + 1).minFac, ?_, hp⟩
  by_contra h
  have h1 : (n.factorial + 1).minFac ∣ n.factorial :=
    Nat.dvd_factorial hp.pos (not_lt.mp h)
  have h2 : (n.factorial + 1).minFac ∣ n.factorial + 1 := Nat.minFac_dvd _
  have h3 : (n.factorial + 1).minFac ∣ 1 := (Nat.dvd_add_right h1).mp h2
  exact hp.one_lt.ne' (Nat.dvd_one.mp h3)
```

`refine ⟨(n.factorial + 1).minFac, ?_, hp⟩` という行は証人と素数の証明を与え、不等式を目標として残します。パート 2 では、セットに上限 $N$ があると仮定し、パート 1 を $N$ に適用します。

```lean
theorem primes_infinite' : {p : ℕ | p.Prime}.Infinite := by
  apply Set.infinite_of_not_bddAbove
  rintro ⟨N, hN⟩
  rcases exists_prime_gt' N with ⟨p, hlt, hp⟩
  have := hN hp
  omega
```

`#print axioms primes_infinite'` は 3 つの標準公理のみを示しています。
:::

::: hint exr:lp-my-prime
`Nat.prime_def` は、`p.Prime` が `2 ≤ p ∧ ∀ m, m ∣ p → m = 1 ∨ m = p` であることを示します。したがって、`rw [Nat.prime_def]` は目標を `MyPrime'` の定義に変換し、`rfl` はそれを閉じます。 2 番目の部分では、`MyPrime 0` は $d = 2$ で失敗します。

```lean
theorem myPrime_iff (p : ℕ) (hp : p ≠ 1) : MyPrime p ↔ MyPrime' p := by
  constructor
  · intro h
    refine ⟨?_, h⟩
    by_contra h2
    have h0 : p = 0 := by omega
    have h3 := h 2 (by rw [h0]; exact dvd_zero 2)
    omega
  · intro h
    exact h.2
```
:::
