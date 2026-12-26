---
title: ある形式から別の形式へ
---

このセクションでは 2 つのツールを使用します。`show_term` は戦術を用語に変換し、`exact?` は目標を達成する用語を Mathlib で検索します。

## 戦術ブロックの用語

戦術 `show_term tac` は、`tac` を実行し、`tac` が作成した用語を「これを試してください」という提案として出力します。ブロックは、`show_term` の下にインデントされた 1 つの戦術または複数の行にすることができます。

```lean
example (p q r : Prop) (hpq : p → q) (hqr : q → r) : p → r := by
  show_term
    intro hp
    apply hqr
    apply hpq
    exact hp
example (p q : Prop) (hp : p) (hq : q) : p ∧ q := by
  show_term constructor <;> assumption
```

```text
Try this:
  [apply] exact fun hp => hqr (hpq hp)
Try this:
  [apply] exact ⟨hp, hq⟩
```

第一期は@fig:tac-openingのものです。 2 行目は、セクション 3.6 のコンビネータ `<;>` を使用します。これは、`constructor` が作成した各ゴールに対して `assumption` を実行します。 `assumption` が行う検索では、用語 (`⟨hp, hq⟩` のペア) には痕跡が残りません。エディターで提案をクリックすると、`show_term` 行の代わりに `exact ⟨hp, hq⟩` が配置されます。

したがって、戦術証明の期間は、その検索よりもはるかに短く、その情報源よりもはるかに長くなる可能性があります。 `rw` という用語は、セクション 3.5 で説明されている `Eq.mpr` および `congrArg` を使用します。このような用語を読んで、戦術が何を行うのかを学びます。ただし、これらの用語をファイルに貼り付けないでください。戦術の方がより明確な情報源です。

## 図書館を検索する

証明における小さな目標のほとんどは、Mathlib がすでに持っている事実です。戦術 `exact?` は、目標を閉じる用語 (目標の仮説と変数に適用される補題) をライブラリで検索します。戦術 `apply?` は、結論が目標と一致し、新しい目標を残す補題も返します。

```lean
example (n : ℕ) : n ≤ n + 1 := by
  exact?
example (a b : ℕ) : a + b = b + a := by
  exact?
example (x : ℝ) : 0 ≤ x ^ 2 := by
  apply?
```

```text
Try this:
  [apply] exact Nat.le_add_right n 1
Try this:
  [apply] exact Nat.add_comm a b
Try this:
  [apply] exact sq_nonneg x
```

各提案には補題に名前が付けられており、その名前が有用な出力となります。 `Nat.le_add_right` は、すべての $n$ および $k$ に対して $n \le n + k$ を示します。 `sq_nonneg` は、順序付けられたリングの正方形は負ではないと言っています。ファイル内の `exact?` の代わりに提案を入力します。検索には時間がかかり、Lean はファイルをチェックするたびに検索をやり直します。

検索で何も見つからない場合、`exact?` はエラーを報告します。これは、事実がこの形式では Mathlib に存在しないこと、目標が偽であること、またはコンテキストにはない仮説が必要であることを意味する可能性があります。 F1、@sec:finding-lemmas は、命名規則による名前、および Mathlib の検索ページなど、補題を見つける他の方法を提供します。

## 戦術証明の途中の用語

2 つの形式は、`exact`、`refine`、`have` の各ステップで混合されます。したがって、用語と戦術の選択は、証明全体に対して一度ではなく、行ごとに行われます。

```lean
example (p q r : Prop) (hp : p) (hqr : q ∧ r) : (p ∧ q) ∧ r := by
  refine ⟨⟨hp, ?_⟩, ?_⟩
  · exact hqr.1
  · exact hqr.2
```

ここで、`⟨⟨hp, ?_⟩, ?_⟩` という用語は証明の形状を固定し、既知の部分を与えます。 2 つの穴は、この順序でゴール `q` および `r` であり、それぞれが突起によって閉じられています。優れた証明は、多くの場合、次のような形式になります。つまり、用語で概要を示し、戦術で作業が必要な穴を埋めます。

::: check chk:tac-translate
1. `show_term` は、`constructor <;> assumption` に対して `exact ⟨hp, hq⟩` を出力します。 `assumption` の検索は用語のどこに行きましたか?
2. ファイル内の `exact?` の代わりに `exact?` という提案を入れるのはなぜですか?
3. 目標は `p ∧ q ∧ r` で、`hq : q` は仮説です。 `refine ⟨?_, hq, ?_⟩` の後にはどの目標が残っていますか?
:::
