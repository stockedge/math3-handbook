---
title: 命名規則
---

Mathlib では、定理の名前はそのステートメントから一定の規則に従って作成されるため、見たことのない名前を推測したり、名前からステートメントを読み取ることができます。

::: definition def:mlib-naming-convention (Naming convention) {lean="none: a rule for writers and reviewers, not a declaration"}
Mathlib の **命名規則** は、宣言の種類とステートメントに基づいて宣言に名前を付ける規則です。定理には、左から右に読むと、その結論の記号を表す単語から成る `snake_case` という名前が付けられます。`_of_` とその後ろに仮説を表す単語が続きます。
:::

## 名前の場合

名前の場合は、その宣言がどのようなものであるかを示します。

- 定理と命題のすべての証明には、`snake_case` の名前が付いています: `mul_comm`、`le_of_lt`。
- 型、命題、構造、クラスには、`UpperCamelCase` の名前が付いています: `Finset`、`LinearMap`、`Module`。
- 関数には、それが返すものの大文字と小文字があります。 `Nat.Prime` は命題を返すため、`UpperCamelCase` になります。 `Nat.succ` と `Finset.card` は数値を返すため、`lowerCamelCase` になります。
- `UpperCamelCase` 内の定理名の一部の名前は、`lowerCamelCase` に記述されます。 `Nat.prime_def_lt` は、`Nat.Prime` に関する定理です。

## 言葉としての記号

この表は、一般的な記号の単語を示しています。

|記号 |単語 |記号 |単語 |記号 |単語 |
| --- | --- | --- | --- | --- | --- |
| `+` | `add` | | | | `zero` |
| `*` | `mul` | | | | `one` |
| `-` (バイナリ) | `sub` | | | | `subset` |
| `-` (単項) | `neg` | | | | `dvd` |
| `/` | `div` | | | | `mem` |
| `⁻¹` | `inv` | | | | `sum` |
| `^` | `pow` | `∧`、`∨` | `and`、`or` | `∘` | `comp` |

$0$ に関するいくつかの事実には独自の言葉があります。`0 < a` の場合は `pos`、`0 ≤ a` の場合は `nonneg`、`a < 0` の場合は `neg`、`a ≤ 0` の場合は `nonpos`、`a ≠ 0` の場合は `ne_zero` です。 Mathlib は、`≥` および `>` ではなく、`≤` および `<` で事実を記述します。そのため、`ge` または `gt` を含む名前はまれです。`ne_of_gt` はその 1 つで、その仮説は `b < a` です。法律の単語は短い: `comm`、`assoc`、`refl`、`symm`、`trans`、`antisymm`、`cancel`、`inj`。

単語は記号の順序に従っているため、`mul_add` は `a * (b + c)` に相当し、`add_mul` は `(a + b) * c` に相当します。方程式の場合、名前は左辺のみを表すことがよくあります。`zero_add` は `0 + a = a`、`two_mul` は `2 * n = n + n` です。

## 結論と仮説

名前が先に結論を言います。仮説は、出現順に `_of_` の後に来ます。 @fig:mlib-name-parts は 2 つの名前をそれぞれの部分に切り分けます。

::: figure fig:mlib-name-parts {fig=f4-mlib-name-parts width=0.65}
Mathlib の 2 つの名前が言葉を切りました。 `Nat.succ_le_iff` は名前空間 `Nat` にあり、その単語はその左側、次に `iff` のシンボルです。 `le_of_lt` は、結論を `le`、次に `of`、次に仮説を `lt` と名付けます。
:::

ステートメントが `↔` である定理は、左辺、次に `iff`、または左辺だけでは定理を区別するのに十分でない場合は両方の辺に名前が付けられます。多くの名前は、文脈から明らかな仮説を省略しています。この表は、`#check` が出力するステートメントとピンの名前を示しています。

|名前 |声明 |読書 |
| ------------------------ | ---------------------------------- | ------------------------------------ |
| `le_of_lt` | `a < b → a ≤ b` | `le`、`lt`から |
| `lt_of_le_of_lt` | `a ≤ b → b < c → a < c` | `lt`、`le` および `lt` から |
| `mul_pos` | `0 < a → 0 < b → 0 < a * b` | `a * b` は正です |
| `sq_nonneg` | `0 ≤ a ^ 2` |平方は負ではありません |
| `ne_of_gt` | `b < a → a ≠ b` | `ne`、`gt`から |
| `Nat.succ_le_iff` | `m.succ ≤ n ↔ m < n` |左側、次に `iff` |
| `not_lt` | `¬a < b ↔ b ≤ a` |左側、その後は何もありません |
| `lt_iff_le_and_ne` | `a < b ↔ a ≤ b ∧ a ≠ b` |両側 |
| `Nat.pos_of_ne_zero` | `n ≠ 0 → 0 < n` | `pos`、`ne_zero`から |
| `Finset.card_le_card` | `s ⊆ t → s.card ≤ t.card` |結論だけ |
| `Nat.Prime.two_le` | `Nat.Prime p → 2 ≤ p` |仮説の名前空間内 |
| `Odd.add_odd` | `Odd a → Odd b → Even (a + b)` |最初の仮説の名前空間内 |

最後の 2 行はドット表記用に作成された名前を示しています。定理は最初の仮説のタイプの名前空間にあるため、セクション 5.4 のように、`hp.two_le` は `hp : p.Prime` に対して機能します。

これらのルールを使用すると、推測に基づいて証明を書くことができ、推測が間違っているかどうかを Lean がすぐに教えてくれます。

```lean
example (a b : ℝ) (ha : 0 < a) (hb : 0 < b) : 0 < a * b := mul_pos ha hb
example (a : ℝ) : 0 ≤ a ^ 2 := sq_nonneg a
example (m n : ℕ) (h : m < n) : m.succ ≤ n := Nat.succ_le_iff.mpr h
example (a b : ℤ) (h : a < b) : a ≤ b := le_of_lt h
example (a b c : ℝ) (hc : 0 < c) (h : a * c ≤ b) : a ≤ b / c := (le_div_iff₀ hc).mpr h
```

## 左、右、素数と下付き文字

2 つの定理が項の側のみで異なる場合、`left` と `right` という言葉はどちら側を示します。 2 つの減算の法則は次のように相殺されます。

```lean
#check add_sub_cancel_left
#check add_sub_cancel_right
```

```text
add_sub_cancel_left.{u_3} {G : Type u_3} [AddCommGroup G] (a b : G) : a + b - a = b
add_sub_cancel_right.{u_1} {G : Type u_1} [AddGroup G] (a b : G) : a + b - b = a
```

この言葉がどの用語を指すかは、定理群ごとに異なる選択であり、選択は変わる可能性があります。 2023 年末時点で、`add_le_add_left` は `b ≤ c → a + b ≤ a + c`、左側に固定期間 `a` を記載しました。ピンには、他の形式が記載されています。

```lean
#check add_le_add_left
```

```text
add_le_add_left.{u_1} {α : Type u_1} {b c : α} [Add α] [LE α] [i : AddRightMono α] (bc : b ≤ c) (a : α) :
  b + a ≤ c + a
```

したがって、使用する前に `left` または `right` で名前を確認してください。素数 `'` は、素数のない名前を持つ定理の変形を示し、多くの場合、他の仮説や弱いクラスが付けられます。添字 `₀` は、構造体のバージョンをゼロのフィールドまたはグループとしてマークします。`le_div_iff₀` には `0 < c` が必要で、順序を持つすべての `GroupWithZero` に対して記述されます。

## 名前を探す

ルールによって存在しない名前が指定されると、Leanは `Unknown identifier` と言います。次に、セクション 1.6 の戦術 `exact?` は、ゴールを閉じる定理をライブラリから検索します。第 6 章では、この検索とその他の検索を、ステートメントの形式と言葉でのステートメントによって説明します。

::: check chk:mlib-naming
1. 定理 `a * b = b * a` と定理 `0 ≤ a → 0 ≤ b → 0 ≤ a + b` の名前を当ててください。
2. `Nat.lt_succ_iff` の声明を読んでください。
3. `div_self` は何を言っていますか?また、どの仮説が必要ですか?
:::
