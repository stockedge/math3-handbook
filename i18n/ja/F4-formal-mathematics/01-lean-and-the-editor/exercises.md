---
title: 演習
---

::: exercise exr:ide-first-run {level=1 lean=true}
@sec:ide-install のように、Lean、VS Code、および Mathlib を含むプロジェクトをインストールするか、Web エディターを開きます。以下のファイルを入力し、各行にカーソルを置き、インフォビューに表示される内容を書き留めます。

```lean
#eval 2 + 2
#eval 2 ^ 100
#check 2 ^ 100
#eval "Lean" ++ " " ++ "4"
```

`2 ^ 100` の答えは 31 桁であるにもかかわらず、なぜ正確なのでしょうか?
:::

::: exercise exr:ide-type-symbols {level=1 lean=true}
@fig:ide-unicode の省略形を使用して、以下の 3 行を入力します。キーボード上にない 12 個の記号が必要です。マウスを移動して 2 つのギリシャ文字を検索するか、名前から推測してください。

```lean
#check fun (f : ℝ → ℝ) (a : ℝ) ↦ ∀ ε > 0, ∃ δ > 0, ∀ x, |x - a| < δ → |f x - f a| < ε
#check ∀ s t : Set ℕ, s ∩ t ⊆ s ∪ t
#check fun (x : ℝ) ↦ x⁻¹
```

次に、最初の行を関数 $f$ と点 $a$ に関するステートメントとして単語で書きます。
:::

::: exercise exr:ide-predict {level=1 lean=true}
各行に何が出力されるか推測してください。次に、行を実行して比較します。

```lean
#eval (7 : ℕ) / 2
#eval (7 : ℚ) / 2
#eval (7 : ℤ) % 3
#eval (-7 : ℤ) % 3
#eval (2 : ℕ) - 3 + 3
#check (1 : ℚ) < 2
```

あなたの推測が間違っていた各行について、Leanのどのルールを知らなかったかを述べてください。
:::

::: exercise exr:ide-goal-steps {level=1 lean=true}
以下の証明の各行の後に目標を紙に書き留めてください。次に証明を入力し、インフォビューで各目標を確認します。

```lean
example (a b c : ℕ) (h1 : a ∣ b) (h2 : b ∣ c) : a ∣ c := by
  obtain ⟨k, hk⟩ := h1
  obtain ⟨l, hl⟩ := h2
  use k * l
  rw [hl, hk]
  ring
```

Mathlib では、`a ∣ b` は、`b = a * c` を持つ `c` があることを示します。
:::

::: exercise exr:ide-fix-five {level=2 lean=true}
以下の各ファイルには 1 つのエラーがあり、Lean のメッセージは破線の下にあります。エラーの種類に名前を付け、メッセージを参考にしてファイルを修正してから実行してください。

1. 証明用語。

```テキスト
例 (a b : ℝ) (hab : a < b) : a ≤ b := hab
   ---
型の不一致
ハブ
タイプがあります
     a < b
ただし、タイプがあることが期待されます
     a ≤ b
   ```

2. 補題。

```テキスト
例 (a b c : ℕ) : a * (b + c) = a * b + a * c := mul_add_distrib a b c
   ---
不明な識別子 `mul_add_distrib`
   ```

3. 書き直し。

```テキスト
例 (x : ℕ) (h : x + 0 = 5) : x = 5 := by
     rw [h]
   ---
戦術 `rewrite` は失敗しました: パターンの出現が見つかりませんでした
     x + 0
ターゲット式で
     x = 5
   ```

4. 2ゴール。

```テキスト
例 (p q : Prop) (hp : p) (hq : q) : q ∧ p := by
コンストラクター
正確な本社
   ---
未解決の目標
右の場合
p q : プロップ
   hp : p
   hq : q
   ⊢ p
   ```

5. 正方形。

```テキスト
例 (x : ℝ) (hx : 2 ≤ x) : 4 ≤ x ^ 2 := by
リナリス
   ---
リナリスは矛盾を見つけることができませんでした
   x : ℝ
   hx : 2 ≤ x
   a✝ : x ^ 2 < 4
⊢ 誤り
失敗しました
   ```
:::

::: exercise exr:ide-sorry-hunt {level=2 lean=true}
以下のファイルには `sorry` が 1 つあります。実行する前に、どの定理が警告を受け、どの定理が `#print axioms` の答えに `sorryAx` を含むかを言ってください。次に、それを実行し、`sorry` をプルーフに置き換えます。

```lean
theorem t1 (n : ℕ) : n ≤ n * n := by
  sorry

theorem t2 (n : ℕ) : n ≤ n * n + 1 := le_trans (t1 n) (Nat.le_succ _)

theorem t3 (n : ℕ) : 0 ≤ n := Nat.zero_le n

theorem t4 : 5 ≤ 5 * 5 + 1 := t2 5

#print axioms t2
#print axioms t3
#print axioms t4
```
:::

::: exercise exr:ide-bullets {level=2 lean=true}
以下の証明は正しいのですが、どの行がどの部分を証明しているのかわかりにくいです。証明の形が 3 つの部分を示すように、ゴールごとにドット `·` で書き換えます。 Lean がまだ受け入れているかどうかを確認してください。

```lean
example (p q r : Prop) (hp : p) (hq : q) (hr : r) : p ∧ (q ∧ r) := by
  constructor
  exact hp
  constructor
  exact hq
  exact hr
```
:::

::: exercise exr:ide-mwe {level=2 lean=true}
以下のファイルは最後の行で失敗します。失敗の最小限の実例を作成します。同じ種類のエラーを表示し、独自の定義を含まない最大 4 行のファイルです。次に、その発言を証明する @sec:ide-errors の戦術を見つけます。

```text
import Mathlib

def u (n : ℕ) : ℕ := 3 * n + 1

theorem u_pos (n : ℕ) : 0 < u n := by
  unfold u
  omega

theorem u_le_sq (n : ℕ) : u n ≤ u n ^ 2 := by
  linarith
```
:::

::: exercise exr:ide-read-docs {level=2 lean=true}
以下の 3 行を実行し、各補題のステートメントを言葉で書きます。次に、Mathlib のドキュメントで最初の補題を見つけて、そのファイルに名前を付けます。

```lean
#check @Finset.sum_range_succ
#check @Nat.lt_two_pow_self
#check @Nat.lt_add_one_of_le
```
:::

::: exercise exr:ide-project {level=3 lean=true}
Mathlib を使用して、この本のバージョンで独自の Lake プロジェクトを作成します。別のバージョンの名前が付いている場合は、`lakefile.toml` と `lean-toolchain` を変更し、`lake update` と `lake exe cache get` を実行します。 2 つのファイルを追加します。

1. `MyProject/Odd.lean` は、定義 `oddSum` と @sec:ide-file の定理 `oddSum_eq` を保持します。
2. `MyProject/OddUse.lean` は `MyProject.Odd` をインポートし、計算ではなく `oddSum_eq` を使用して `oddSum 100 = 10000` を証明します。

両方のファイルを `MyProject.lean` にインポートし、`lake build` を実行します。 `Odd.lean` が `MyProject.OddUse` もインポートするとどうなりますか?
:::

::: exercise exr:ide-twice-sum {level=3 lean=true}
Lean で、合計 $0 + 1 + \dots + n$ の 2 倍が $n(n + 1)$ であることを証明します。 `oddSum_eq` の証明をモデルとして使用し、各行の後の目標を読んでください。

```lean
example (n : ℕ) : 2 * ∑ i ∈ Finset.range (n + 1), i = n * (n + 1) := by
  sorry
```

なぜステートメントは 2 による除算ではなく、係数 2 を使用して記述されているのでしょうか?
:::

::: exercise exr:ide-source {level=3 lean=true}
(Ctrl または Cmd を押しながら) その名前をクリックして、プロジェクトから補題 `Finset.sum_range_succ` のソースを開きます。 Mathlib のどのファイルにありますか?エディターが表示する行は、合計ではなく積に関するものです。その上の行を読んで、その理由を推測してください。その直前にある定理はどれですか?ファイルの先頭にある docstring を読んで、そのファイルが何についてのものかを 1 文で言います。
:::

::: exercise exr:ide-release-notes {level=4 source=demoura2021}
Lean の言語リファレンスには、各バージョンのリリース ノートがあります (`lean-lang.org`)。数か月離れた 2 つのバージョンの Lean を選択します。各バージョンのメモを読み、以前は機能していたファイルを破壊する可能性のある変更点をリストします。名前の変更、動作が異なる方法、デフォルトを変更したオプションなどです。それぞれの変更について、ファイルが影響を受けていることをユーザーがどのように発見し、そのファイルがどのように修正されたかを述べます。なぜ証明アシスタントはすべての古い名前やすべての古い行動を永久に保持できないのでしょうか?
:::
