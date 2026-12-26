---
title: 単語で検索する
---

名前またはパターンによる検索には、ステートメントのシンボルが必要です。 「コーシーの平均値定理」など、定理は本の名前だけで知っていて、Mathlib でどのように記述されているかは知らないことがあります。次に、単語で検索します。

## Leanサーチ

LeanSearch は、北京大学 [@gao2024leansearch] で構築された、単語による Mathlib の検索エンジンです。その作成者は、Mathlib の各公式ステートメントを、言語モデルを使用して英語の非公式ステートメントに翻訳し、そのペアをデータベースに保存しました。クエリは、まず言語モデルによってより長く、より正確に作成され、次に、単語ではなく意味の類似性によって非公式のステートメントと比較されます。したがって、クエリ「コーシー平均値定理」では、名前にこれらの単語が含まれない補題 `exists_ratio_deriv_eq_ratio_slope` が見つかります。ピンでのステートメントは次のとおりです。

```text
exists_ratio_deriv_eq_ratio_slope (f : ℝ → ℝ) {a b : ℝ} (hab : a < b) (hfc : ContinuousOn f (Set.Icc a b))
  (hfd : DifferentiableOn ℝ f (Set.Ioo a b)) (g : ℝ → ℝ) (hgc : ContinuousOn g (Set.Icc a b))
  (hgd : DifferentiableOn ℝ g (Set.Ioo a b)) : ∃ c ∈ Set.Ioo a b, (g b - g a) * deriv f c = (f b - f a) * deriv g c
```

言葉で言えば、$f$ と $g$ が $[a, b]$ 上で連続で、$(a, b)$ 上で微分可能である場合、$(g(b) - g(a))\, f'(c) = (f(b) - f(a))\, g'(c)$ を持つ $(a, b)$ 内に $c$ が存在します。これは本の定理であり、割り算のない形式なので、仮説 $g'(c) \ne 0$ は必要ありません。

セクション 6.3 のライブラリ `LeanSearchClient` は、ファイルから単語でクエリを送信します。

```text
#leansearch "Cauchy mean value theorem."
```

答えは、得点順に名前を含む行 `#check` として返されます。単語を検索すると、おそらく正しいと思われる候補のリストが得られますが、証拠は得られません。 `#check` で各回答を確認し、そのステートメントを読んでください。モデルは、ステートメントが単語ではクエリに近いが、仮説では異なる補題を高くランク付けできます。

## サービスは行ったり来たり

Web サービスは、誰かが料金を支払い、維持し続けるサーバーに依存しています。執筆日時点では、LeanSearch の Web ページが開きましたが、各検索は `Internal Server Error` で失敗し、コマンド `#leansearch` は `Could not parse response from LeanSearch server` で失敗しました。以前の言語エンジンである Moogle は終了しました。 `LeanSearchClient` は 2025 年 10 月にサポートを削除しました。3 番目のサービスである LeanStateSearch は目標自体を取得します。言葉のない戦術 `#search` は現在の目標をそれに送信します。

したがって、自分のコンピュータで動作するセクション 6.1 から 6.3 の方法を学び、サービスをヘルプとして使用してください。次に説明するドキュメントとソースは常にそこにあります。

## ドキュメント

Mathlib のドキュメントは、ソースから作成された Web サイトであり、各モジュール [@mathlib2026] のページがあります。このページには、各宣言とそのステートメントおよびその docstring がファイルの順序でリストされます。名前の検索ボックスがあり、名前の任意の部分から名前を検索できます。

各モジュールは、ファイルを説明する docstring で始まります。対数のモジュールの始まりは次のとおりです。

```text
# Real logarithm

In this file we define `Real.log` to be the logarithm of a real number. As usual, we extend it from
its domain `(0, +∞)` to a globally defined function. We choose to do it so that `log 0 = 0` and
`log (-x) = log x`.
```

著者の言葉を借りれば、これはセクション 6.1 の規則です。`Real.log` は各実数の値を持ちます。多くのモジュールの docstring には「主な定義」および「主なステートメント」という見出しがあり、ファイルの重要な名前がリストされています。まずはそちらをお読みください。

## ソース

Mathlib のソースはプロジェクトの `.lake/packages/mathlib` にあります。 `grep` で検索すると、ファイルと行を含む各ステートメントと各証明の単語が見つかります。この検索では、名前に `log` と `sub_one` が含まれる定理がリストされます。

```text
$ cd .lake/packages/mathlib
$ grep -rnE "^theorem [a-z_]*log[a-z_]*sub_one" Mathlib | cut -d" " -f1-2
Mathlib/Analysis/SpecialFunctions/Log/Basic.lean:259:theorem log_lt_sub_one_of_pos
Mathlib/Analysis/SpecialFunctions/Log/Basic.lean:306:theorem log_le_sub_one_of_pos
Mathlib/RingTheory/PowerSeries/Log.lean:147:theorem subst_log_exp_sub_one
```

ソースは、ドキュメントに記載されていないこと、つまり各補題の証明、著者のコメント、およびそれに近い補題を示しています。ファイルは名前空間 `Real` にあるため、ソースでは `Real.log x` ではなく `log x` が書き込まれることに注意してください。ソース内でフルネームを検索すると見つかりません。

## 人に尋ねる

すべての検索が失敗した場合は、尋ねてください。 Lean コミュニティにはチャット サーバー Zulip があり、「X のコードはありますか?」という質問用のチャネルがあります。ステートメントと `sorry` を含むコンパイル可能な短いファイルを提供し、読者がそれをエディターに貼り付けることができるようにします。多くの場合、答えは名前、または Mathlib が事実を別の形式で記述する理由です。

::: check chk:srch-words
1. 単語で検索すると、名前にクエリの単語が含まれない補題が見つかるのはなぜですか?
2. Mathlib のソースでは `log_le_sub_one_of_pos` と書かれ、ドキュメントでは `Real.log_le_sub_one_of_pos` と書かれています。なぜ？
3. Web サービスが応答しない場合に役立つ場所を 2 つ挙げてください。
:::
