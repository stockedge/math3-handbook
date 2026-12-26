---
title: スタイルとリンター
---

何百人もの人によって書かれた 240 万行のライブラリは、1 つのスタイルを持っている場合にのみ読み続けられます。 Mathlib にはスタイル ガイドがあり、そのルールのほとんどは、各プル リクエストで実行される *linters* と呼ばれるプログラムによってチェックされます。リンターには、入力時に実行されるものと、コマンド `#lint` を使用してオンデマンドで実行されるものがあります。

## フォームのルール

各ファイルはセクション 5.3 のヘッダーで始まり、各定義には docstring と、それが何であるかを示すコメント `/-- ... -/` が含まれています。 1 行の文字数は最大 100 文字です。戦術による証明は、ステートメントの行末の `by` で始まり、その戦術は 2 つのスペースでインデントされます。関数は `fun x ↦ x + 1` と書き、矢印は `↦` です。

スタイルのリンターは、Mathlib ではオンですが、オンにしない限り、他のプロジェクトではオフになります。長い行リンターがオンの場合、100 文字を超えるステートメントでは次の警告が表示されます。

```text
warning: This line exceeds the 100 character limit, please shorten it!

Note: This linter can be disabled with `set_option linter.style.longLine false`
```

他のリンターは Lean の一部であり、どこにでもあります。未使用変数のリンターは、`theorem F4.foo (n : ℕ) (h : 0 < n) : 0 ≤ n := Nat.zero_le n` の `h` のように、証明で使用されない仮説について警告します。そのような仮説を削除します。定理の各使用者はそれを証明する必要があります。

## コマンド #lint

コマンド `#lint` は、現在のファイルの宣言に対してライブラリのリンターを実行します。このファイルには 3 つの欠陥があります。

```text
namespace F4

def triple (n : ℕ) : ℕ := 3 * n

theorem triple_pos (n : ℕ) (h : 0 < n) (k : ℕ) : 0 < triple n := by
  unfold triple
  omega

@[simp] theorem triple_zero_add (n : ℕ) : triple (0 + n) = 3 * n := by
  simp [triple]

end F4

#lint only docBlame unusedArguments simpNF
```

このコマンドは 3 つすべてを検索します。そのレポートはエラーであるため、エラーのあるプロジェクトをビルドすることはできません。

```text
-- Found 3 errors in 3 declarations (plus 2 automatically generated ones) in the current file with 3 linters

/- The `docBlame` linter reports:
DEFINITIONS ARE MISSING DOCUMENTATION STRINGS:
This linter can be disabled with `@[nolint docBlame]`. -/
#check F4.triple /- definition missing documentation string -/

/- The `simpNF` linter reports:
SOME SIMP LEMMAS ARE NOT IN SIMP-NORMAL FORM.
Please change the lemma to make sure their left-hand sides are in simp normal form.
To learn about simp normal forms, see
https://leanprover-community.github.io/extras/simp.html#simp-normal-form
and https://lean-lang.org/doc/reference/latest/The-Simplifier/Simp-Normal-Forms/.
This linter can be disabled with `@[nolint simpNF]`. -/
#check F4.triple_zero_add /- Left-hand side simplifies from
  F4.triple (0 + n)
to
  F4.triple n
using
  simp only [*, @zero_add]
Try to change the left-hand side to the simplified term! -/

/- The `unusedArguments` linter reports:
UNUSED ARGUMENTS.
This linter can be disabled with `@[nolint unusedArguments]`. -/
#check F4.triple_pos /- 1 unused argument:
  argument 3: (k : ℕ) -/
```

最初と最後の欠点は明らかです。`triple` には docstring がなく、`triple_pos` には決して使用されない引数 `k` があります。 2 つ目は、`simp` について説明する必要があります。属性 `@[simp]` は、左から右に書き換える戦術 `simp` のルールに定理を追加します。用語の *単純正規形* は、`simp` がそれを作成するものです。左辺が単純正規形でない単純規則は役に立ちません。`simp` は最初に `0 + n` を `zero_add` によって `n` に書き換えますが、その後は左辺 `triple (0 + n)` は発生しません。第 7 章では、`simp` について説明します。これは 3 つの障害が修復されたファイルです。 `#lint` は、すべてのチェックに合格したことを報告します。

```lean
namespace F4

/-- Three times a natural number. -/
def triple (n : ℕ) : ℕ := 3 * n

theorem triple_pos (n : ℕ) (h : 0 < n) : 0 < triple n := by
  unfold triple
  omega

@[simp] theorem triple_add (m n : ℕ) : triple (m + n) = triple m + triple n := by
  unfold triple
  ring

end F4

#lint only docBlame unusedArguments simpNF
```

## 廃止予定

セクション 5.5 の `add_le_add_left` の例に示すように、Mathlib 内の名前は変更されます。名前を変更すると、古い名前を使用している各プロジェクトが壊れる可能性があるため、古い名前は *非推奨* エイリアスとして数か月間残ります。ピンでは、素数が無限に存在するという定理に新しい名前が付けられ、ファイル `Mathlib/Data/Nat/PrimeFin.lean` には次の行が含まれた古い名前が保持されます。

```text
@[deprecated (since := "2026-07-09")] alias infinite_setOf_prime := infinite_setOfPred_prime
```

古い名前を使用する証明は引き続き機能しますが、新しい名前を示す警告が表示されます。

```text
example : {p | Nat.Prime p}.Infinite := Nat.infinite_setOf_prime
```

```text
warning: `Nat.infinite_setOf_prime` has been deprecated: Use `Nat.infinite_setOfPred_prime` instead

Hint: Replace the deprecated name:
  Nat.infinite_setOfP̲r̲e̲d̲_prime
```

```lean
example : {p | Nat.Prime p}.Infinite := Nat.infinite_setOfPred_prime
```

日付は、古い名前がいつ廃止されるかを示しています。新しいバージョンの Mathlib に移行するプロジェクトは、まず各非推奨の警告を削除してから、次に進む必要があります。ピンでは、Mathlib には 5820 の非推奨の名前が保持されており、属性 `deprecated` の各宣言をテストするセクション 5.1 のようなプログラムによってカウントされます。

## 事実ごとに 1 つの場所

Mathlib では、ステートメントが意味をなす最下位のファイルに、最も一般的な形式で各事実を 1 回記述します。 `a < b → a ≤ b` という事実は、フォルダー `Order` 内の予約注文ごとに `le_of_lt` であり、`ℕ`、`ℤ`、`ℝ` の 1 つの定理ではありません。 `h : (2 : ℝ) < 3` を持つユーザーは `h.le` を書き込み、第 4 章のクラス インスタンスは `ℝ` の事前順序を見つけます。 1 つの事実のコピーが 2 つあると、それらに基づいて構築された定理が分割され、各ユーザーは両方を知っている必要があります。

査読者が新しい定理について質問しました。それはすでにライブラリにあるのでしょうか、あるいはより一般的な形式でしょうか?そのファイルは、それを必要とするすべてのファイルに対して十分に小さいものですか?必要以上に輸入していないか？

::: check chk:mlib-style
1. `#lint` が警告ではなくエラーを報告するのはなぜですか?
2. 単純なルールの左側は `x * 1` です。なぜ駄目なのでしょうか？
3. Mathlib が非推奨の名前を数か月間保持し、すぐに削除しないのはなぜですか?
:::
