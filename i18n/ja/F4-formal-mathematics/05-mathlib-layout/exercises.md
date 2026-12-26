---
title: 演習
---

::: exercise exr:mlib-guess-ten {level=1 lean=true}
セクション 5.5 の規則からこれら 10 個の事実の名前を推測し、それぞれの推測を `#check`: $a + b = b + a$ でチェックします。 $a \cdot (b \cdot c) = (a \cdot b) \cdot c$; $a + 0 = a$; $a \cdot 0 = 0$; $a - a = 0$; $a < b \to b < c \to a < c$; $a \le b \to b \le a \to a = b$; $0 \le |a|$; $0 < a \to 0 < b \to 0 < a + b$; $\neg (a < a)$。
:::

::: exercise exr:mlib-find-files {level=1 lean=true}
セクション 5.2 の関数 `F4.moduleOf` を使用して、`Finset.card`、`Real.sqrt`、`Matrix.det`、`Nat.gcd`、および `ZMod` を宣言するモジュールを見つけます。それぞれについて、最上位のフォルダーが期待していたものであるかどうかを判断します。
:::

::: exercise exr:mlib-read-header {level=1}
以下は、Mathlib スタイルのファイルのヘッダーです。

```text
module

public import Mathlib.Algebra.Order.Ring.Lemmas
public import Mathlib.Data.Nat.Prime.Defs
import Mathlib.Tactic.NormNum

/-!
# Primes are at least two
-/
```

(a) このファイルはどのファイルをインポートしますか? (b) ファイル `B` は、このファイルだけをインポートします。 `B` は 3 つのファイルのうちどれを使用できますか? (c) インポートされた 3 つのファイルの深さが 40、30、および 55 である場合、このファイルの深さはどれくらいですか?
:::

::: exercise exr:mlib-dot-read {level=1 lean=true}
実数を `h : a ≤ b` および `h' : b ≤ c` とし、自然数 `p` を `hp : p.Prime` とします。それぞれの用語が何を表しているかを言ってから、`#check` で確認してください: `h.trans h'`、`h.antisymm`、`hp.two_le`、`hp.pos`、`p.succ`。
:::

::: exercise exr:mlib-names-to-statements {level=2 lean=true}
これら 5 つの定理のステートメントを名前から書き、`#check` と比較してください: `mul_self_nonneg`、`Nat.lt_succ_iff`、`neg_add_cancel`、`abs_sub_comm`、`Nat.le_of_lt_succ`。
:::

::: exercise exr:mlib-import-chain {level=2 lean=true}
ファイル `Mathlib.LinearAlgebra.Dimension.Finrank` は、他のファイルを通じて `Mathlib.Order.Basic` をインポートします。ヘッダーを読んで、最初から 2 番目までのインポートのチェーンを見つけます。チェーンの長さはどれくらいですか? 2 つのファイルの深さで許容される最小の長さはどれくらいですか?
:::

::: exercise exr:mlib-namespace-file {level=2 lean=true}
再帰によって `/-- The sum of the first n odd numbers. -/ def oddSum : ℕ → ℕ` を定義し、`oddSum n = n ^ 2` を定理 `oddSum_eq_sq` として証明する名前空間 `F4.Seq` を持つファイルを作成します。定理を名前空間の外で 2 回使用します。1 回目は完全名で、もう 1 回目は `open F4.Seq in` の後に使用します。
:::

::: exercise exr:mlib-section-variables {level=2 lean=true}
線形順序に関する 3 つの事実を `variable {α : Type*} [LinearOrder α] (a b c : α)` の 1 つのセクションに記述します (`min a b ≤ a`、`min a b = min b a`、および `max a b ≤ c ↔ a ≤ c ∧ b ≤ c`)。それぞれをMathlibの定理で証明してください。次にセクションの終了後に `#check` の各定理を表示し、それぞれがどの変数を取ったかを言います。
:::

::: exercise exr:mlib-lint-repair {level=2 lean=true}
このファイルには、`#lint` または Lean のリンターが検出する 4 つの欠陥があります。それらを見つけて、`#lint` が通過するようにファイルを修復します。

```text
namespace F4

def sq (n : ℕ) : ℕ := n * n

theorem sq_pos (n : ℕ) (h : 0 < n) (m : ℕ) : 0 < sq n := by
  unfold sq
  exact Nat.mul_pos h h

@[simp] theorem sq_add_zero (n : ℕ) : sq (n + 0) = n * n := rfl

theorem sq_le (n : ℕ) (h : 1 ≤ n) : n ≤ sq n := Nat.le_mul_self n

end F4
```
:::

::: exercise exr:mlib-folder-count {level=3 compute=true}
Mathlib のチェックアウトで `examples/F4/mathlibstats` を実行し、`NumberTheory` のファイルと行をカウントします。次に、最上位の各フォルダーで `theorem` または `lemma` で始まる行を数え、1000 行ごとに最も多くの定理を持つ 5 つのフォルダーを示します。なぜこれが定理の数ではないのでしょうか?
:::

::: exercise exr:mlib-rename {level=3 lean=true}
これらの定理は正しいですが、その名前はセクション 5.5 の規則を破っています。それぞれに Mathlib が付ける名前を付けて、Mathlib がすでにその名前を持っているかどうかを `#check` で確認します。

```text
theorem positive_product (a b : ℝ) (ha : 0 < a) (hb : 0 < b) : 0 < a * b := mul_pos ha hb
theorem SquareNonneg (a : ℝ) : 0 ≤ a * a := mul_self_nonneg a
theorem le_from_lt (a b : ℕ) (h : a < b) : a ≤ b := le_of_lt h
theorem two_times (n : ℕ) : n + n = 2 * n := (two_mul n).symm
theorem prime_ge_2 (p : ℕ) (hp : p.Prime) : 2 ≤ p := hp.two_le
```
:::

::: exercise exr:mlib-reverse-closure {level=3 compute=true}
ファイル $b$ に対して、$b$ を直接または他のファイルを通じてインポートするファイルをカウントする関数を `examples/F4/mathlibstats` に追加します。 `tiny` (セクション 5.3) でテストし、次にピンで `Mathlib.Order.Basic` と `Mathlib.LinearAlgebra.FiniteDimensional.Lemmas` でテストします。テキストには 7933 と 1673 が示されています。カウントが大きいファイルへの変更は、深さの大きいファイルへの変更よりもコストがかかるのはなぜですか?
:::

::: exercise exr:mlib-depth-proof {level=3}
$G$ を周期のない有限有向グラフとする。 (a) $G$ にはエッジ アウトのない頂点があることを証明します。 (b) 各辺が後の頂点から前の頂点に向かうように、$G$ の頂点をリストできることを証明します。 (c) @alg:mlib-count がどのようにしてそのようなリストを提供できるのか、またなぜこの順序でファイルをコンパイルできるのかを説明してください。
:::

::: exercise exr:mlib-one-library {level=4 source=mathlib2020}
Mathlib のコミュニティとその設計に関する 2020 年の Mathlib に関する論文をお読みください。別個のプロジェクトを持つコアの代わりに 1 つのライブラリを使用する 2 つの理由と、その 2 つのコストを 1 ページに記述します。この章のカウントを証拠として使用してください。
:::

::: exercise exr:mlib-port {level=4 source=baanen2025}
2025 年の Mathlib のメンテナンスに関する論文で、Lean 3 から Lean 4 への移植の説明を読んでください。移植がインポート グラフの順序で行われた理由と、それにかかった時間について @fig:mlib-import-depth が述べていることを述べてください。 Lean 4 に付属の命名規則を 1 つ変更してください。
:::
