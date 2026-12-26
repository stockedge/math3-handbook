---
title: 検索、うまくいきました
---

このセクションでは、ステートメントから最終証明までの 1 回の検索をたどり、各ステップとサーバーが提供したその結果を示します。この事実は N1、@exr:elem-exp-inequalities から来ています: それぞれの実際の $x > -1$ と $x \ne 0$ について、
$$
\ln(1 + x) < x .
$$
@fig:srch-worked は、手順を 1 行で示します。

::: figure fig:srch-worked {fig=f4-srch-worked width=1.0}
このセクションの検索手順。最初の 3 つは失敗します。名前の推測、ゴールの `exact?`、ゴールの Loogle パターンです。 4 番目は、目標を $\ln y < y - 1$ の形式に変更し、その後 `exact?` がセクション 6.1 の補題を見つけます。戦術 `linarith` で証明が完了します。
:::

## ステップ 1: 名前を推測する

結論は`Real.log (1 + x) < x`です。慣例によれば、右辺は左辺の変数であるため、`log`、`one_add`、`lt`、`self` と読み取られます。したがって、最初の推測は `Real.log_one_add_lt_self` です。

```text
#check Real.log_one_add_lt_self
```

```text
error: Unknown constant `Real.log_one_add_lt_self`
```

## ステップ 2: 正確ですか?

```text
example (x : ℝ) (hx : -1 < x) (h0 : x ≠ 0) : Real.log (1 + x) < x := by exact?
```

```text
error: `exact?` could not close the goal. Try `apply?` to see partial suggestions.
```

## ステップ 3: パターン

Loogle クエリ `⊢ Real.log (1 + _) < _` では、その定数を使用する 27 の宣言が見つかりませんでした。より緩やかなクエリ `Real.log (1 + _)` では 15 個の補題が見つかりました。そのうちの 1 つは `Real.log_one_add_le_self` で、$x > -1$ に対して $\ln(1 + x) \le x$ を記述します。しかし、これは弱い不等式であり、ピン `#check` は `Unknown constant` を報告します。セクション 6.3 で警告したように、補題はピンよりも新しいです。したがって、3 つの検索のいずれも、目標に記載されている補題を見つけられませんでした。

## ステップ 4: 目標を変更する

セクション 6.1 で $\ln y < y - 1$ の補題を見つけましたが、それは同じ事実です。 $y = 1 + x$ の場合、仮説 $x > -1$ と $x \ne 0$ は $y > 0$ と $y \ne 1$ となり、結論は $\ln(1 + x) < (1 + x) - 1 = x$ になります。

では、なぜ `exact?` はそれを見つけられなかったのでしょうか?補題の結論は `Real.log ?y < ?y - 1` です。これを `Real.log (1 + x) < x` と統合するには、検索で `?y` を `1 + x` に設定し、その後、`1 + x - 1` を `x` と等しくする必要があります。これら 2 つの項は実数としては等しいですが、同じ項ではなく、統一では実数の代数は実行されません。検索では、ライブラリの形式で目的の補題のみが見つかります。したがって、$y$ の仮説をコンテキストに含めて、その形式で目標を入力します。

```lean
example (x : ℝ) (hx : -1 < x) (h0 : x ≠ 0) : Real.log (1 + x) < 1 + x - 1 := by
  have h1 : 0 < 1 + x := by linarith
  have h2 : 1 + x ≠ 1 := by
    intro h
    apply h0
    linarith
  exact?
```

```text
Try this:
  [apply] exact Real.log_lt_sub_one_of_pos h1 h2
```

## ステップ5: 証明

残りは算数です。補題は $\ln(1 + x) < 1 + x - 1$ を与え、`linarith` はこれを $\ln(1 + x) < x$ に変換します。

```lean
theorem F4.log_one_add_lt_self {x : ℝ} (hx : -1 < x) (h0 : x ≠ 0) :
    Real.log (1 + x) < x := by
  have h1 : 0 < 1 + x := by linarith
  have h2 : 1 + x ≠ 1 := by
    intro h
    apply h0
    linarith
  have h3 := Real.log_lt_sub_one_of_pos h1 h2
  linarith
```

2 つの `have` ステップは補題の仮説を証明し、`linarith` は両方のステップを終了します。 Mathlib にはピンに定理がないため、定理には名前空間 `F4` にステップ 1 という名前が付いています。

## 検索が教えてくれること

コストを計算します。失敗した 3 つのステップは合わせて 1 分もかからず、ステップ 4 には 1 つのアイデア、つまり $y = 1 + x$ の置換が必要でした。これがいつものパターンです。ライブラリはファクトのきれいな形式 (ここでは $\ln y < y - 1$) を持ち、ゴールは置換または代数恒等によってシフトされた形式を持ちます。検索では変化を見抜けません。そうすれば、残りは検索によって行われます。

N1 は、$e^x > 1 + x$ から両辺の対数を取ることで同じ事実を証明しました。 @exr:srch-worked-exp は、`Real.add_one_lt_exp` を使用して、Leanでそのルートをたどるように要求します。

::: check chk:srch-worked
1. `exact?` が `Real.log (1 + x) < x` では失敗したのに、`Real.log (1 + x) < 1 + x - 1` では成功したのはなぜですか?
2. `linarith` はステップ 5 の最後にゴールを閉じるために何を使用しますか?
3. Loogle の新しい Mathlib には `Real.log_one_add_le_self` があります。なぜこのセクションの目的が証明されないのでしょうか?
:::
