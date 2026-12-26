---
title: ソリューション
---

## 小切手の答え

::: answer chk:srch-guess
1. 最後に適用された関数が名前の最初に来るため、$e^{\ln x} = x$ は `Real.exp_log` になります。その仮説 $0 < x$ は名前には含まれていません。

```text
Real.exp_log {x : ℝ} (hx : 0 < x) : Real.exp (Real.log x) = x
```

2. 補題は $\ln 3 \le 3 - 1$ を与え、`linarith` は $3 - 1 = 2$ を計算します。

```lean
example : Real.log 3 ≤ 2 := by
  have h := Real.log_le_sub_one_of_pos (x := 3) three_pos
  linarith
```

3. `le` を `lt` に変更するか元に戻し、`_of_pos` などの末尾を追加または削除します。名前空間も確認してください。接頭辞 `Real.` が付いている名前と付いていない名前を試してください。
:::

::: answer chk:srch-library-search
1. 補題 `Nat.lt_two_pow_self` は、仮説なしで、すべての $n$ に対して $n < 2^n$ を示します。その結論はゴールと統合され、新しいゴールは残らないため、検索は `h` なしでゴールを閉じます。
2. `apply?` は、補題の結論が目標と一致するかどうかのみをチェックします。新しい目標が真であるかどうかはチェックされないため、提案によって `1 < 1` などの誤った目標が残る可能性があります。
3. ヒューリスティックにより、検索で試行する用語が選択されます。保持される用語は他の用語と同様にカーネルを通過するため、間違った用語は拒否されます。 `exact?` によって見つかった証明は、入力した証明と同じくらい信頼できます。
:::

::: answer chk:srch-pattern
1. クエリ `Real.sqrt (?x ^ 2) = |?x|` は、これらの定数を持つ 8 つの宣言の中から 1 つ一致する `Real.sqrt_sq_eq_abs` を検索します (2026 年 12 月 15 日)。
2. はい、できます。各 `_` は独自の穴であるため、パターンは $\ln a \le b - 1$ と $a \ne b$ にも一致します。 2 つの穴 `?x` は同じ項を取る必要があります。 2026 年 12 月 15 日、Mathlib にはより広い形式の補題がないため、両方のクエリで同じ単一の補題が見つかりました。
3. このサービスはプロジェクトのピンよりも新しい Mathlib を実行するため、補題を新規にしたり名前を変更したりできます。または、ファイルが補題のモジュールをインポートしていません。補題のモジュールは、Loogle の名前の下に表示されます。
:::

::: answer chk:srch-words
1. エンジンは、クエリの意味を、言語モデルが各補題に対して記述した非公式のステートメントと比較します。補題の名前はこの比較には関与しません。
2. ファイルは補題の前に `namespace Real` を開くため、補題のフルネームには接頭辞 `Real.` が付きます。ドキュメントにはフルネームが記載されています。
3. エディター内の戦術 `exact?`、`apply?`、および `rw?`、およびプロジェクトのフォルダー `.lake/packages/mathlib` 内の Mathlib ソース上の `grep`。どちらもマシン上で実行できます。
:::

::: answer chk:srch-missing
1. ID は 1 つの要素 $x$ の力のみを使用し、これらは各リング内で交換されます。したがって、数学には交換法則は必要ありません。その証拠は、`nlinarith` は可換リングでのみ機能し、`[Ring α]` では `linarith failed to find a contradiction` のピンで失敗します。 `Ring` のバージョンには手書きの証明が必要です。
2. 慣例により、名前は `sq_add_one_pos` です。ピンでは、`#check sq_add_one_pos` は `Unknown identifier` を与えますが、2026 年 12 月 15 日の Loogle クエリ `⊢ 0 < _ ^ 2 + 1` では 447 件の宣言の中で一致が見つかりませんでした。戦術 `positivity` がその事実を証明しています。
3. `nlinarith` を定義するファイルは、オーダーとリングの低位ファイルをインポートします。低ファイルが `nlinarith` をインポートした場合、インポート グラフにはサイクルがあり、Leanはサイクルを拒否します。
:::

::: answer chk:srch-worked
1. 統一では代数は行われません。 `Real.log ?y < ?y - 1` では、左側は `?y := 1 + x` を示し、右側は用語 `1 + x - 1` であり、用語 `x` ではありません。 2点目は右側が表記通り`1 + x - 1`なので条件は同じです。
2. 仮説 `h3 : Real.log (1 + x) < 1 + x - 1` を使用します。 `Real.log (1 + x)` は未知数として扱われ、$1 + x - 1 = x$ は線形演算です。
3. $\ln(1 + x) \le x$ と記載されていますが、`<` ではなく、`≤` となります。目標には厳密な不等式が必要です。また、ピンは付いておりません。
:::

## ソリューション

::: solution exr:srch-exact-ten
各 `exact?` はサーバー上に 1 行を出力し、これらの行がそれを置き換えます。

```lean
example (a b : ℝ) : |a * b| = |a| * |b| := abs_mul a b
example (a : ℝ) : a ≤ |a| := le_abs_self a
example (x : ℝ) : 0 < Real.exp x := Real.exp_pos x
example (a b : ℝ) (h : a < b) : Real.exp a < Real.exp b := Real.exp_lt_exp.mpr h
example (x : ℝ) : 0 ≤ Real.sqrt x := Real.sqrt_nonneg x
example : Real.log 1 = 0 := Real.log_one
example (n : ℕ) : n < n + 1 := lt_add_one n
example (m n : ℕ) : Nat.gcd m n ∣ m := Nat.gcd_dvd_left m n
example (s t : Finset ℕ) (h : s ⊆ t) : s.card ≤ t.card := Finset.card_le_card h
example (a b : ℝ) : min a b ≤ a := Std.min_le_left
```

(j) の答えは、Mathlib ではなく、コア ライブラリの名前空間 `Std` にあります。検索では、インポートされたすべての名前が試行されます。
:::

::: solution exr:srch-loogle-five
2026 年 12 月 15 日に、サービスは次のような答えを出しました。

|事実 |クエリ |最初のステップ |名前 |
| --- | --- | --- | --- |
| (a) | `Real.exp (_ + _) = _` | 40 | `Real.exp_add` |
| (b) | `Real.log ?a < Real.log ?b ↔ _` | 25 | `Real.log_lt_log_iff` |
| (c) | `Nat.Prime ?p → ?p ∣ _ * _ → _` | 35 | `Nat.Prime.dvd_or_dvd` |
| (d) | `|?a - ?b| = |?b - ?a|` | 118 | `abs_sub_comm` |
| (e) | `?a ∣ ?b → 0 < ?b → ?a ≤ ?b` | 60 | `Nat.le_of_dvd`、`Int.le_of_dvd` |

(b) では、補題に仮説 $0 < x$ と $0 < y$ がありますが、パターンではそれらについて言及していません。 (e) では、Loogle はステートメント内の任意の場所で仮説を照合するため、仮説が別の順序で来てもパターンは補題を見つけます。
:::

::: solution exr:srch-guess-family
```lean
#check Real.add_one_lt_exp
#check Real.exp_pos
#check Real.exp_le_exp
#check Real.exp_lt_exp
```

```text
Real.add_one_lt_exp {x : ℝ} (hx : x ≠ 0) : x + 1 < Real.exp x
Real.exp_pos (x : ℝ) : 0 < Real.exp x
Real.exp_le_exp {x y : ℝ} : Real.exp x ≤ Real.exp y ↔ x ≤ y
Real.exp_lt_exp {x y : ℝ} : Real.exp x < Real.exp y ↔ x < y
```

(a) では、厳密な形式で `lt` が追加され、名前に仮説が含まれません。 (c)と(d)では、`↔`には左側の名前が付いています。
:::

::: solution exr:srch-rw-choose
サーバー上で、`rw?` は次のように出力しました。

```text
Try this:
  [apply] rw [NonUnitalNormedCommRing.mul_comm]
  -- no goals
```

補題はノルムリングの交換法則です。 $\mathbb{R}$ がそのようなリングであるためこれが適用されますが、規範は目標とは何の関係もありません。一般法則 `mul_comm` も同じように書き換えられます。

```lean
example (a b c : ℝ) : (a + b) * c = c * (a + b) := by rw [mul_comm]
```

書き換えにより左側が `c * (a + b)` に変わり、`rw` が `rfl` でゴールを閉じます。
:::

::: solution exr:srch-f1-steps
`exact?` を検索すると、5 つの補題のうち 4 つが見つかります。 2 番目の目標では、`Nat.factorial_pos` の後に 1 ステップの演算が必要になるため、失敗します。

```lean
open Nat

example (n : ℕ) : 0 < n ! := factorial_pos n
example (n : ℕ) : n ! + 1 ≠ 1 := by have := factorial_pos n; omega
example (m : ℕ) (h : m ≠ 1) : (Nat.minFac m).Prime := Nat.minFac_prime h
example (m : ℕ) : Nat.minFac m ∣ m := Nat.minFac_dvd m
example (p n : ℕ) (hp : 0 < p) (h : p ≤ n) : p ∣ n ! := dvd_factorial hp h
```

3 番目のゴールの場合、`exact?` には `Nat.minFac_prime_iff.mpr h` が印刷されました。 `Nat.minFac_prime` という名前は慣例に従い、より短くなります。
:::

::: solution exr:srch-missing-style
ピンで、ゴール上の`exact?`はピンを閉じることができなかったと報告しています。 2026 年 12 月 15 日、Loogle クエリ `⊢ 0 < _ ^ 2 + _ + 1` では 447 件の宣言の中に一致するものが見つかりませんでした。二乗和は $2(x^2 + x + 1) = (x + 1)^2 + x^2 + 1$ で、`nlinarith` は 2 つのヒントからそれを求めます。

```lean
example (x : ℝ) : 0 < x ^ 2 + x + 1 := by
  nlinarith [sq_nonneg (x + 1), sq_nonneg x]

namespace F4

/-- In a strictly ordered commutative ring, `x ^ 2 + x + 1` is positive. -/
theorem sq_add_self_add_one_pos {α : Type*} [CommRing α] [LinearOrder α]
    [IsStrictOrderedRing α] (x : α) : 0 < x ^ 2 + x + 1 := by
  nlinarith [sq_nonneg (x + 1), sq_nonneg x]

end F4
```

セクション 6.5 の `F4.sq_sub_self_add_one_pos` のように、名前は左から右に結論を読みます。
:::

::: solution exr:srch-apply-read
サーバー上の最初の 10 件の提案は、`a < b` で次の目標を残します。

| |提案 |残りゴール |真実？ |
| --- | --- | --- | --- |
| 1 | `Nat.add_lt_add` | `a ^ 2 < b ^ 2`、`1 < 1` |いいえ |
| 2 | `Nat.add_lt_add_right` | `a ^ 2 < b ^ 2` |はい |
| 3 | `Nat.add_lt_add_iff_right.mpr` | `a ^ 2 < b ^ 2` |はい |
| 4 | `Nat.add_lt_add_of_lt_of_le` | `a ^ 2 < b ^ 2`、`1 ≤ 1` |はい |
| 5 | `Nat.add_lt_add_of_le_of_lt` | `a ^ 2 ≤ b ^ 2`、`1 < 1` |いいえ |
| 6 | `Nat.add_lt_of_lt_sub` | `a ^ 2 < b ^ 2 + 1 - 1` |はい |
| 7 | `Nat.add_lt_of_lt_sub'` | `1 < b ^ 2 + 1 - a ^ 2` |はい |
| 8 | `Nat.lt_sub_iff_add_lt.mp` | `a ^ 2 < b ^ 2 + 1 - 1` |はい |
| 9 | `Nat.add_lt_iff_lt_sub_right.mpr` | `a ^ 2 < b ^ 2 + 1 - 1` |はい |
| 10 | `Nat.lt_sub_iff_add_lt'.mp` | `1 < b ^ 2 + 1 - a ^ 2` |はい |

提案 1 と 5 では、誤った目標 `1 < 1` が残ります。提案 2 では、最も簡単な真の目標が残ります。

```lean
example (a b : ℕ) (h : a < b) : a ^ 2 + 1 < b ^ 2 + 1 := by
  refine Nat.add_lt_add_right ?_ 1
  exact Nat.pow_lt_pow_left h two_ne_zero
```
:::

::: solution exr:srch-worked-exp
コンテキストに $1 + x > 0$ があり、仮説 $1 + x < e^x$ がある場合、`exact?` は `exact (Real.log_lt_iff_lt_exp h1).mpr h` を出力します。補題には、$a > 0$ に対する $\ln a < b \leftrightarrow a < e^b$ が記載されています。

```lean
example {x : ℝ} (hx : -1 < x) (h0 : x ≠ 0) : Real.log (1 + x) < x := by
  have h1 : 0 < 1 + x := by linarith
  have h := Real.add_one_lt_exp h0
  exact (Real.log_lt_iff_lt_exp h1).mpr (by linarith)
```

$x \ne 0$ はすでに `Real.add_one_lt_exp` の仮説であるため、証明にはセクション 6.6 の 5 つのステップに対して 3 つのステップがあります。 `linarith` は $x + 1 < e^x$ を $1 + x < e^x$ に変換します。
:::

::: solution exr:srch-unify
(a) `?a := a`、`?b := b`、`?c := c`。

(b) `?a := x`。

(c) なし。目標の左側は和であり、結論の左側は積です。両者を入れ替えると、ゴールは `2 * x = x + x` と `?a := x` になります。

(d) `?a := x`、`?b := y`。

(e) なし。左辺は `?y := 1 + x` で、`?y - 1` は `1 + x - 1` という用語であり、`x` という用語ではありません。

コンテキストに各補題が必要とする仮説がある場合、検索は (a)、(b)、(d)、および (c) をスワップで閉じることができます。閉じることができません(e)。
:::

::: solution exr:srch-words-translate
```lean
example {α β γ : Type*} (f : β → γ) (g : α → β) (hf : Function.Injective f)
    (hg : Function.Injective g) : Function.Injective (f ∘ g) :=
  Function.Injective.comp hf hg
example (p m n : ℕ) (hp : p.Prime) : p ∣ m * n ↔ p ∣ m ∨ p ∣ n :=
  Nat.Prime.dvd_mul hp
example (x : ℝ) : Real.sqrt (x ^ 2) = |x| := Real.sqrt_sq_eq_abs x
example (f g : ℝ → ℝ) (hf : Continuous f) (hg : Continuous g) :
    Continuous (fun x => f x + g x) :=
  Continuous.fun_add hf hg
```

4 つの名前はすべて `exact?` から来ています。 (d) では、`fun x => f x + g x` という形式により `Continuous.fun_add` という名前が付けられます。補題 `Continuous.add` は、`f + g` についても同じ事実を述べています。
:::

::: solution exr:srch-a1-fact
最初のクエリ `Function.Injective ⇑?f ↔ Function.Surjective ⇑?f` では、エラー `cannot coerce to function ?f`: パターンでは `?f` が何であるかを示していません。定数によるクエリ `LinearMap, Function.Injective, Function.Surjective, FiniteDimensional` では、2026 年 12 月 15 日に 10 件の宣言が見つかり、そのうち 2 番目が事実です。ステートメントの `exact?` を検索すると、同じ補題が見つかりました。

```lean
example {K V : Type*} [Field K] [AddCommGroup V] [Module K V] [FiniteDimensional K V]
    (f : V →ₗ[K] V) : Function.Injective f ↔ Function.Surjective f :=
  LinearMap.injective_iff_surjective
```

補題は除算リング `K` のみを要求するため、A1 のステートメントよりも一般的です。
:::

::: solution exr:srch-time-imports
以下のコマンド `#f4time` は、プロセス内の 1 つのコマンドの時間を測定します。インポートごとに 1 回ずつ、計 3 回の検索を行ってファイルに保存します。

```text
import Mathlib.Order.Basic
open Lean Elab Command in
elab "#f4time " c:command : command => do
  let t0 ← IO.monoMsNow
  elabCommand c
  let t1 ← IO.monoMsNow
  logInfo m!"{t1 - t0} ms"

#f4time example (a b c : ℕ) (h : a ≤ b) : a + c ≤ b + c := by exact?
#f4time example (a b : ℕ) (h : a < b) : a ≤ b := by exact?
#f4time example (a b : ℕ) : a + b = b + a := by exact?
```

サーバーでは、負荷がかかっているため、3 つの検索に次の時間がかかりました。

|インポート |最初の検索 | 2番目 | 3番目 |
| --- | --- | --- | --- |
| `Mathlib.Order.Basic` | 4.7秒 | 0.08秒 | 0.15秒 |
| `Mathlib` | 120.9秒 | 0.37秒 | 2.6秒 |

最初の検索では、インポートされたすべての宣言からステップ 1 のツリーが構築され、プロセスへのグローバル参照によってそれが保持されます。後の検索では同じツリーが使用されるため、ステップ 2 と 3 の料金のみがかかります。2 番目のファイルの 3 回目の検索は 2 回目よりもコストがかかります。考えられる原因は、Mathlib の多くの補題が `_ + _ = _ + _` 形式の結論を持ち、検索でそれぞれの補題がテストされ、両側が入れ替わられていることです。
:::

::: solution exr:srch-generalize
$\mathbb{R}$ で検索すると、`two_mul_le_add_sq a b` が出力されました。証明に必要なのは $(a - b)^2 \ge 0$ と環の法則だけなので、厳密に順序付けられた可換環で機能します。

```lean
theorem F4.two_mul_le_add_sq {α : Type*} [CommRing α] [LinearOrder α]
    [IsStrictOrderedRing α] (a b : α) : 2 * a * b ≤ a ^ 2 + b ^ 2 := by
  nlinarith [sq_nonneg (a - b)]

#check two_mul_le_add_sq
```

```text
two_mul_le_add_sq.{u} {R : Type u} [CommSemiring R] [LinearOrder R] [ExistsAddOfLE R] [MulPosStrictMono R]
  [AddLeftReflectLE R] [AddLeftMono R] (a b : R) : 2 * a * b ≤ a ^ 2 + b ^ 2
```

Mathlib には、接頭辞 `F4` のない同じ名前の補題があります。そのクラスは私たちのクラスよりも弱く、可換半環なので否定がなく、いくつかの順序クラスがあります。したがって、$a - b$ には差がないため、証明が失敗する $\mathbb{N}$ にも当てはまります。 Mathlib の証明では $(a - b)^2$ は使用できません。一般的なバージョンではより多くの作業が必要となるため、ライブラリではこれらすべてのタイプについて一度だけそれを明示しています。
:::

::: solution exr:srch-discrimination-tree
検索では、インポートされた各宣言のタイプが `forallTelescope` で開かれるため、仮説はローカル変数になり、結論のみが保持されます。関数 `InitEntry.fromExpr` は、結論をラベルのリストに変換します。つまり、先頭の定数とその引数の数、次に引数のラベルが順番に表示されます。各変数または未知は、各用語と一致するラベル `*` になります。ツリーは遅延型です。最初の検索で必要なときに 6500 個の宣言のタスクに組み込まれ、プロセスへのグローバル参照によって後の検索のために保持されます。

結論が `?p` のみである補題には 1 つのラベル `*` が付けられ、3 つの未知数を含む方程式にはラベル `Eq * * *` が付けられます。このような補題は、あらゆる目標の候補になります。ソースはこれら 2 つのフォームをツリーから削除します。それらを別のリストに保持し、最初のパスで何も見つからなかった場合にのみそれらを試行します。

結論が `↔` である補題はツリーに 3 回入ります。 `↔` のゴールの場合はそのまま 1 回、その片側のゴールの場合は `Iff.mp` と `Iff.mpr` のそれぞれに 1 回ずつ入ります。答えは、@exr:srch-exact-ten の `Real.exp_lt_exp.mpr h` のように、`.mp` または `.mpr` を示します。検索では、非推奨の名前やメタプログラミングの名前も除外されます。
:::

::: solution exr:srch-history
この論文によると、Lean 3 の `tidy` と `simp` のバリアントでは、使用されたスクリプトと補題がリストされる可能性があります。トレースは検索よりも高速で壊れにくいため、呼び出しはファイル [@mathlib2020] 内でそれ自体を置き換えることができます。

Lean 4 では、これがすべての検索戦術のルールです。戦術 `exact?` は `exact` 行を 1 つ出力し、`apply?` は残りの目標を含む `refine` 行を出力します。戦術 `simp?` は、使用した補題のリストを含む `simp only` 呼び出しを出力します。

```lean
example (a b : ℝ) : (a + b) * 0 + a = a := by simp?
```

```text
Try this:
  [apply] simp only [mul_zero, zero_add]
```

ゲインは Lean 3 と同じです。印刷された行のチェックにはほとんどコストがかからず、検索に依存しません。後でライブラリを変更しても、ファイル内の別の補題を検索で選択することはできません。制限は、行がライブラリの名前に関連付けられていることです。補題の名前が変更されるか非推奨になると、改行が行われますが、`simp` 呼び出しは引き続き機能する可能性があります。また、`simp only` リストは長くて読みにくい場合があります。 Mathlib は、証明の最終ステップとしてリストなしで `simp` を保持し、別の場所で `simp only` を要求するため、単純な補題のセットの変更によって壊れる証明が少なくなります。
:::
