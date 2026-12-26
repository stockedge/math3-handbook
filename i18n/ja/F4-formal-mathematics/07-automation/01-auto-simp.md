---
title: 単純な
---

戦術 `simp` は、最もよく使用される戦術です。適用される補題がなくなるまで、多くの補題を使用して目標を一度に何度も何度も書き換えます。このセクションでは、どの補題が使用されるか、何を計算するか、およびどのように問題が発生する可能性があるかについて説明します。

## 何も変わらないまで書き直す

第 3 章では、`rw [h]` を使用しました。これは、ゴール内の方程式 `h` の左側を見つけて、右側に一度置き換えます。 `simp` は、大規模な補題セットに対して同じことを行い、1 ステップ後には停止しません。自然数を超える目標は次のとおりです。

```lean
example (a b : ℕ) : (a + 0) * 1 + 0 * b = a := by simp?
```

疑問符は、`simp` に、使用した補題を出力するよう要求します。

```text
Try this:
  [apply] simp only [add_zero, mul_one, zero_mul]
```

@fig:auto-simp-rewrite に手順を示します。 `simp` は、表現を内側から外側へと訪問します。 `add_zero` を使用して `a + 0` を `a` に書き換え、次に `mul_one` を使用して `a * 1` から `a` に書き換え、次に `zero_mul` を使用して `0 * b` から `0` に書き換え、さらに `add_zero` を使用して新しい `a + 0` を `a` に書き換えます。目標は `a = a` になり、これを `simp` が `True` に書き換えて閉じます。

::: figure fig:auto-simp-rewrite {fig=f4-auto-simp-rewrite width=0.6}
`(a + 0) * 1 + 0 * b = a` 上の `simp` の手順。各矢印は 1 回の書き換えであり、補題が付けられています。書き直した部分はカラーです。最後のステップでは、辺が等しい方程式が `True` に変換され、ゴールは閉じられます。
:::

補題は、Mathlib が進行中に構築するセットから取得されます。属性 `@[simp]` でマークされた補題がそれに加わります。

::: definition def:auto-simp-set (Simp set) {lean="none: a table of the elaborator, not a mathematical object"}
**simp set** は、リストが指定されていない場合に `simp` が使用する補題のセットです。各補題は方程式 `l = r` または同値 `P ↔ Q` であり、`simp` はそれを左から右に使用します。方程式ではない命題`P`をステートメントとする補題を`P = True`とする。補題は、属性 `@[simp]` で宣言された場合に simp セットに結合します。
:::

::: definition def:auto-normal-form (Normal form) {lean="none: a property of an expression with respect to a set of rules"}
$R$ を書き換えルールのセットとする。 $R$ のルールがそのどの部分にも適用されない場合、式は $R$ の **正規形式** になります。式 $e$ の正規形は、$e$ が有限ステップで書き換えられる正規形の式です。
:::

したがって、`simp` は、可能であれば、単純セットの目標の標準形式を計算します。ゴールが`True`になったらゴールクローズです。方程式の両辺が同じ正規形になると、方程式も `True` になります。目標が変更されても `True` にならない場合、`simp` は新しい目標を残します。何も変化しない場合、`simp` はエラー `simp made no progress` で失敗します。

それぞれの書き換えには証明、つまり補題が適切な場所に適用されます。 `simp` はこれらの証明をゴールの 1 つの証明項にまとめ、カーネルはその項をチェックします。したがって、セクション 6.2 と同じ理由で、`simp` による証明は `rw` による証明と同じくらい安全です。

## シンプルが残すもの

`simp` は、目標を閉じずに変更することがよくあります。ここでは、単純集合は $a + 1 \le b + 1$ を $a \le b$ に変換しますが、仮説は調べません。

```lean
example (a b : ℕ) (h : a ≤ b) : a + 1 ≤ b + 1 := by
  simp only [add_le_add_iff_right]
  exact h
```

`simp` に `h` を使用させる方法は 3 つあります。原則として `simp [h]` とすると、`simp` は `a ≤ b` を `True` に書き換えます。 `simpa using h` と書きます。これは、ゴールと `h` を同様に単純化し、その後、`h` でゴールを閉じます。または、`h` 自体を `simp at h` で簡略化します。最後の形式は、仮説に適切な内容が間違った形式で含まれている場合に一般的です。

```lean
example (x : ℝ) (h : 2 * x + 0 = 6 * 1) : x = 3 := by
  simp only [add_zero, mul_one] at h
  linarith
```

単純集合の一部の補題には仮説があります。次に、`simp` は、やはり単純化して、仮説を証明できる場合にのみ補題を使用します。実数上の $x / x = 1$ の場合、`simp` には $x \ne 0$ が必要です。 `simp [hx]` でゴールは閉じます。プレーンな `simp` を使用して、Leanは残りの目標を示します。

```text
x : ℝ
⊢ ¬x = 0
```

## シンプのみとシンプ？

Mathlib の単純なセットには数千の補題が含まれており、それは毎週増加します。現在機能する `simp` による証明は、Mathlib の更新後に新しい補題によって目標が別の形式に書き換えられると、機能しなくなる可能性があります。 `simp only [add_zero, mul_one, zero_mul]` による証明はリストされた補題のみを使用するため、単純集合には依存しません。速度も速くなります。

通常の作業方法はこれです。 `simp` と書いて、ゴールが閉じられることを確認します。次に、`simp?` と書き込み、その呼び出しを出力される行に置き換えます。プレーン `simp` は、証明の分岐の終わり、つまりゴールを閉じる場所でのみ使用してください。セクション 7.6 でこの点に戻ります。

## 独自の単純な補題

補題は、右側が左側よりも単純な場合に優れた単純な補題となり、書き直すたびに目標が正規形式に近づきます。ここで、定義はそれを展開する補題を取得します。

```lean
def F4.double (n : ℕ) : ℕ := n + n

@[simp] theorem F4.double_eq (n : ℕ) : F4.double n = 2 * n := by
  unfold F4.double
  omega

example (n : ℕ) : F4.double n + F4.double 0 = 2 * n := by
  simp only [F4.double_eq, mul_zero, add_zero]
```

最後の行に `simp?` があるため、Lean は `simp only [F4.double_eq, mul_zero, add_zero]` という行を正確に出力しました。 Mathlib は、単純正規形と呼ばれる規則に従います。概念ごとに、通常の形式として 1 つの形式が選択され、単純な補題によって他の形式がその形式に書き換えられます。たとえば、`¬ (a = b)` が標準形式であり、`a ≠ b` はそれに書き換えられます。そのため、上記のゴールは `¬x = 0` と印刷されています。

## ループ

一連のルールは永久に書き換えることができます。以下に、前後に書き直す 2 つの補題を示します。

```lean
def F4.f (n : ℕ) : ℕ := n
def F4.g (n : ℕ) : ℕ := n
theorem F4.f_eq (n : ℕ) : F4.f n = F4.g n := rfl
theorem F4.g_eq (n : ℕ) : F4.g n = F4.f n := rfl
```

どちらの補題も真ですが、一緒にすると正規形がありません。`F4.f n` は `F4.g n` になり、さらに `F4.f n` (@fig:auto-simp-loop) になります。ゴール `F4.f n = n` に対する `simp [F4.f_eq, F4.g_eq]` の呼び出しでは、2 つの警告とエラーが表示されます。

```text
warning: Possibly looping simp theorem: `F4.f_eq`

Note: Possibly caused by: `F4.g_eq`

Hint: You can disable a simp theorem from the default simp set by passing `- theoremName` to `simp`.
error: Tactic `simp` failed with a nested error:
maximum recursion depth has been reached
use `set_option maxRecDepth <num>` to increase limit
use `set_option diagnostics true` to get diagnostic information
```

(`F4.g_eq` の警告は、名前が交換されても同じです。) 解決策は、一方向を維持することです。通常どおり、必要な形式を選択し、それを書き換える補題のみを指定します。決して両方向に `@[simp]` をタグ付けしないでください。単純集合の補題がループの原因となる場合は、`simp [-F4.g_eq]` を使用して 1 つの呼び出しからその補題を削除します。

::: figure fig:auto-simp-loop {fig=f4-auto-simp-loop width=0.7}
前後に書き直す 2 つの補題。各補題はそれ自体は正規形ですが、一緒になって循環を形成し、`simp` は再帰の限界で停止します。
:::

可換性は 1 つの補題のループを与えるようです。`add_comm` は `a + b` を `b + a` に書き換え、その後その逆に書き換えます。 `simp` は、変数を並べ替えるだけのこのような補題を特別な方法で処理します。結果が前の項よりも小さい場合にのみ、項の固定順序でそれらが使用されます。したがって、`a + b` は `b + a` に書き換えられるかどうかは関係ありませんが、元に戻ることはありません。 `add_comm` と `add_left_comm` では、和の方程式の両辺が同じ順序になります。

```lean
example (a b c : ℕ) : a + b + c = c + b + a := by
  simp only [add_comm, add_left_comm]
example (a b c : ℕ) : a + b + c = c + b + a := by ac_rfl
```

2 つの補題がないと、単純セットに補題が含まれないため、`simp` は `simp made no progress` で失敗します。戦術 `ac_rfl` は結合性と可換性のみを必要とする方程式を証明し、セクション 7.3 の `ring` はそれ以上のことを行います。

::: check chk:auto-simp
1. `simp` が `True` ではない通常の形になった場合、ゴールはどうなりますか?
2. 上記の `F4.double_eq` が単純集合に含まれているのに、なぜ `@[simp] theorem foo (n : ℕ) : 2 * n = F4.double n` は悪い単純補題なのでしょうか?
3. 証明の途中で `simp` と記述すると、Mathlib の更新後に証明が中断されます。何を書けば良かったのでしょうか？
:::
