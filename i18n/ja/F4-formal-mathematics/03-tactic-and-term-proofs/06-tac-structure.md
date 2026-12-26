---
title: 構造化された証明
---

10行の証明をリストとして読むことができます。 50 行の証明には構造が必要です。読者は、どの事実がどの順序で証明され、各事件がどこで終わるのかを確認する必要があります。 Lean にはそのためのツールがあり、それらは紙の証明で使用されるものと同じツールです。つまり、名前付きのステップ、目標の縮小、およびケースです。

## 名前付きステップ: あれば十分

戦術 `have h : A := by tac` は、事実 `A` を証明し、それを `h` という名前でコンテキストに追加します。これは、紙上の校正刷りの「まず $A$ を表示する」というステップです。戦術 `suffices h : A by tac` はその逆です。つまり、`A` で十分であり、ブロック `tac` は `h : A` からのゴールを証明します。その後の目標は`A`です。

```lean
example (n : ℕ) (h : 3 ≤ n) : 9 ≤ n ^ 2 := by
  suffices h' : 3 * 3 ≤ n * n by
    rw [sq]
    exact h'
  exact Nat.mul_le_mul h h
```

最初のブロックは、$n^2 = n \cdot n$ と $3 \cdot 3$ は $9$ を計算するため、$3 \cdot 3 \le n \cdot n$ で十分であることを示しています。最後の行は、2 つの不等式を乗算することによって削減された目標を証明します。理論上、これは「$9 \le n \cdot n$ であることを示すだけで十分であり、これは $3 \le n$ から続きます」となります。還元が証明のアイデアである場合は `suffices` を使用し、事実である場合は `have` を使用します。

どちらの戦術も同じ種類の用語、つまり `A` の証明と、`h` がその証明に名前を付ける目標の証明を構築します。 2 つの部分を記述する順序が異なります。

## 一度に多くのゴール

1 つの戦術によって達成されたゴールには、多くの場合、同じ証拠が必要です。 2 つのツールを使用すると、繰り返しを省くことができます。 `all_goals tac` は各ゴールで `tac` を実行します。コンビネーター `t <;> s` は、`t` を実行し、その後、`t` が作成した各ゴールに対して `s` を実行します。

```lean
example (p q r : Prop) (hp : p) (hq : q) (hr : r) : (p ∧ q) ∧ r := by
  refine ⟨⟨?_, ?_⟩, ?_⟩
  all_goals assumption
example (p q r : Prop) (hp : p) (hq : q) (hr : r) : (p ∧ q) ∧ r := by
  refine ⟨⟨?_, ?_⟩, ?_⟩ <;> assumption
```

`refine` の後には 3 つの目標があり、Leanはそれらを達成した戦術にちなんで名前を付けています。

```text
case refine_1
p q r : Prop
hp : p
hq : q
hr : r
⊢ p

case refine_2
p q r : Prop
hp : p
hq : q
hr : r
⊢ q

case refine_3
p q r : Prop
hp : p
hq : q
hr : r
⊢ r
```

戦術 `assumption` は、同じタイプの仮説でゴールをクローズするため、3 つすべてをクローズします。戦術 `any_goals tac` は `all_goals` に似ていますが、`tac` が少なくとも 1 つの目標に取り組んだ場合に成功します。目標が同じ場合には、これらのツールを使用してください。各目標に独自の証明が必要な場合、各目標の注目点がより明確になります。

## 名前別のケース

戦術 `case name => tac` は、リスト内にある `name` という名前の目標に焦点を当てます。 `induction` および `cases` の場合、名前はコンストラクターの名前です。

```lean
example (n : ℕ) : 0 + n = n := by
  induction n
  case zero => rfl
  case succ k ih => rw [Nat.add_succ, ih]
```

行 `case succ k ih =>` は、ケースの変数、つまり `k + 1` の `k` と帰納の仮説 `ih : 0 + k = k` にも名前を付けます。名前がない場合、Leanは証明で使用できない名前をそれらに付けます。これはインフォビューに短剣で表示されます。 @sec:tac-basic と同様、フォーム `induction n with` と行 `| zero => ...` および `| succ k ih => ...` は同じことを行います。

## 目標のツリー

帰納法による証明によってツリーが作成されます。ルートに目標があり、その下に各戦術が残す目標が示されます。 F1、第 7 章の式 $2 \sum_{i=0}^{n} i = n(n+1)$ は次のとおりです。

```lean
theorem F4.sum_id (n : ℕ) : 2 * ∑ i ∈ Finset.range (n + 1), i = n * (n + 1) := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, mul_add, ih]
    ring
```

@fig:tac-goal-tree は目標を示します。 `succ` の場合、`Finset.sum_range_succ` は合計から最後の項を取り出し、`mul_add` は係数 $2$ を 2 つの部分に分散し、`ih` は $2 \sum_{i=0}^{k} i$ を $k(k + 1)$ に置き換えます。残された目標は多項式の恒等式であり、`ring` がそれを証明します。

::: figure fig:tac-goal-tree {fig=f4-tac-goal-tree width=1.0}
`F4.sum_id` の証明の目標。`Finset.range` は `range` と書かれます。戦術 `induction` は目標をケース `zero` と `succ` に分割し、ケース `succ` には仮説 `ih` があります。各パスはゴールのないボックスで終わります。証明文では、この木の戦術を左から右へ歩く順番に列挙しています。
:::

## より長い証拠

これは、$\sqrt 2$ が非合理であることを証明する最初のステップである F1 の補題です。$n^2$ が偶数であれば、$n$ は偶数です。

```lean
theorem F4.even_of_sq_even (n : ℤ) (h : Even (n ^ 2)) : Even n := by
  by_contra hn
  have hodd : Odd n := Int.not_even_iff_odd.mp hn
  obtain ⟨k, rfl⟩ := hodd
  have hsq : ¬Even ((2 * k + 1) ^ 2) := by
    rw [Int.not_even_iff_odd]
    exact ⟨2 * k ^ 2 + 2 * k, by ring⟩
  exact hsq h
```

証明は紙上の証明の形をしています。 $n$ が偶数ではないとします。そうすると、$n$ は奇数なので、$n = 2k + 1$ になります。 `obtain` のパターン `rfl` では、$n$ の代わりに $2k + 1$ が配置されるため、`h` は $(2k + 1)^2$ に関するステートメントになります。次に、$(2k + 1)^2 = 2(2k^2 + 2k) + 1$は奇数なので偶数ではありません。これは `h` と矛盾します。

各 `have` はファクトをその名前とタイプとともに述べているため、読者は情報ビューなしで証明を追うことができます。 `hsq` の証明はその下にインデントされているので、読者は読み飛ばしても構いません。

## レイアウトのルール

Mathlib は証明のスタイルを保持しており、そのルールにより長い証明が読みやすくなります。

- `<;>` または `;` と結合された短い戦術を除いて、各ラインに 1 つの戦術。
- 戦術が複数のゴールを達成した場合の各ゴールのフォーカス ドット `·` と、そのドットの下に各ゴールの証拠がインデントされます。
- 後で証明で使用される各仮説の名前。その仮説が出現する場所 (`intro`、`obtain`、`case`、または `have`) に付けられます。
- 読者が知っておく必要がある各事実のタイプを含む `have` と、目標の削減がアイデアである場合の `suffices` です。
- 完成したプルーフには `show_term` または `exact?` は残りません。

::: check chk:tac-structure
1. 上記の `suffices` 証明を `suffices` の代わりに `have` に書き換えます。
2. `constructor <;> assumption` と `constructor; assumption` の違いは何ですか?
3. `F4.even_of_sq_even`の証明で、`obtain ⟨k, rfl⟩ := hodd`の次の`h`は何ですか？
:::
