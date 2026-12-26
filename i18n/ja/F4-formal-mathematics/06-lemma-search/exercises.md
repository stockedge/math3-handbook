---
title: 演習
---

::: exercise exr:srch-exact-ten {level=1 lean=true}
`exact?` を使用して各目標の補題を見つけ、`exact?` を出力される行に置き換えます。目標で特に指定がない限り、変数は実数です。 (a) $|a \cdot b| = |a| \cdot |b|$。 (b) $a \le |a|$。 (c) $0 < e^x$。 (d) $a < b \to e^a < e^b$。 (e) $0 \le \sqrt{x}$。 (f) $\ln 1 = 0$。 (g) $n : \mathbb{N}$、$n < n + 1$の場合。 (h) $m, n : \mathbb{N}$、$\gcd(m, n) \mid m$の場合。 (i) 自然数の有限集合 $s$ の場合、$s \subseteq t \to |s| \le |t|$。 (j) $\min(a, b) \le a$。
:::

::: exercise exr:srch-loogle-five {level=1}
ファクトごとに Loogle クエリを作成して実行し、見つかった名前を付けます。 (a) 合計の指数は指数の積です。 (b) 対数は、$(0, \infty)$ 上で `↔` として厳密に増加しています。 (c) 積を割る素数は、因数の 1 つを割ります。 (d) 差の絶対値が対称である。 (e) 正の自然数の約数は最大でも数です。各クエリについて、最初のステップを通過した宣言の数を言います。
:::

::: exercise exr:srch-guess-family {level=1 lean=true}
補題 `Real.add_one_le_exp` は $x + 1 \le e^x$ を示します。これらの近隣の名前を推測し、それぞれの推測を `#check` で確認します。 (a) $x \ne 0$ の場合は $x + 1 < e^x$。 (b) $0 < e^x$。 (c) $e^a \le e^b \leftrightarrow a \le b$; (d) $e^a < e^b \leftrightarrow a < b$。
:::

::: exercise exr:srch-rw-choose {level=1 lean=true}
実数の場合は、ゴール `(a + b) * c = c * (a + b)` で `rw?` を実行します。それはどの補題を示唆していますか?また、なぜそれが奇妙な選択なのか?自分ならどのリライトを書きますか?
:::

::: exercise exr:srch-f1-steps {level=2 lean=true}
素数が無限に存在するという F1 の証明は、$n! + 1$ の素因数 $p$ をとり、$p > n$ を示します。この章の方法を使用して各ステップの補題を見つけ、各目標を 1 行で証明します。

```text
example (n : ℕ) : 0 < n ! := sorry
example (n : ℕ) : n ! + 1 ≠ 1 := sorry
example (m : ℕ) (h : m ≠ 1) : (Nat.minFac m).Prime := sorry
example (m : ℕ) : Nat.minFac m ∣ m := sorry
example (p n : ℕ) (hp : 0 < p) (h : p ≤ n) : p ∣ n ! := sorry
```

`open Nat` をゴールの上に置きます (表記は `n !`)。
:::

::: exercise exr:srch-missing-style {level=2 lean=true}
`exact?` と Loogle クエリによって、実際の $x$ に対する $0 < x^2 + x + 1$ という事実が Mathlib にないことを示します。 `nlinarith`と二乗和で証明してください。次に、それを Mathlib のスタイルで記述します。最も一般的な型で、規則の名前、docstring、および独自の名前空間を使用します。
:::

::: exercise exr:srch-apply-read {level=2 lean=true}
`h : a < b` で自然数のゴール `a ^ 2 + 1 < b ^ 2 + 1` に対して `apply?` を実行します。最初の 10 個の提案のうち、誤った目標を残すものにマークを付けます。真の目標だけを残すものを選択し、証明を完了します。
:::

::: exercise exr:srch-worked-exp {level=2 lean=true}
N1 は $e^x > 1 + x$ から $\ln(1 + x) < x$ を証明します。 Lean ではこのルートに従います。 `Real.add_one_lt_exp` から開始し、$1 + x > 0$ の $1 + x < e^x$ を $\ln(1 + x) < x$ に変える補題を検索で見つけます。あなたの証明の長さとセクション 6.6 の証明の長さを比較してください。
:::

::: exercise exr:srch-unify {level=2}
目標と補題の結論の各ペアについて、それらを統合する未知数の値を与えるか、未知数が存在しない理由を述べます。 (a) `a * c ≤ b * c` および `?a * ?c ≤ ?b * ?c`。 (b) `2 * x = x + x` および `2 * ?a = ?a + ?a`。 (c) `x + x = 2 * x` および `2 * ?a = ?a + ?a`。 (d) `Real.log (x * y) = Real.log x + Real.log y` および `Real.log (?a * ?b) = Real.log ?a + Real.log ?b`。 (e) `Real.log (1 + x) < x` および `Real.log ?y < ?y - 1`。方程式の両辺を入れ替えても、`exact?` を閉じることができるのはどれですか?
:::

::: exercise exr:srch-words-translate {level=2 lean=true}
各事実をLeanステートメントとして記述し、任意の方法でその補題を見つけ、名前を付けます。 (a) 2 つの単射関数の合成は単射関数です。 (b) 素数は、2 つの自然数のうちの 1 つを割り算する場合にのみ、2 つの自然数の積を割り算します。 (c) $x^2$ の平方根は $|x|$ です。 (d) $\mathbb{R}$ から $\mathbb{R}$ までの 2 つの連続関数の和は連続です。
:::

::: exercise exr:srch-a1-fact {level=3 lean=true}
A1 は、有限次元の空間上の線形写像 $T \colon V \to V$ が全射的である場合にのみ単射的であることを証明します。 Mathlib でこの事実を名前なしで検索して見つけます。試した各クエリとその結果を書き留め、フィールド `K` と空間 `V` についてLeanで事実を述べ、補題で証明します。
:::

::: exercise exr:srch-time-imports {level=3 lean=true}
自然数のゴール `a + c ≤ b + c` 上のファイル内の最初の `exact?` を、`import Mathlib` で 1 回、`import Mathlib.Order.Basic` で 1 回計測します。次に、別の目標を持つ 2 番目の `exact?` を各ファイルに配置します。セクション 6.2 の手順を使用して、2 回目の検索のコストが最初の検索よりも低くなる理由を説明します。
:::

::: exercise exr:srch-generalize {level=3 lean=true}
実数の $2ab \le a^2 + b^2$ を証明します。次に、証明が機能する最も一般的な型を見つけ、そこに規則に従って名前を付けて補題を記述し、Mathlib でそれを検索します。存在する場合は、その名前とクラスを自分のものと比較してください。
:::

::: exercise exr:srch-discrimination-tree {level=4 source=lean2026librarysearch}
Lean 4 のライブラリ検索のソース (`v4.36.0` タグの `src/Lean/Meta/Tactic/LibrarySearch.lean`) と、それが使用する識別ツリーを読みます。ツリーが補題の結論をどのように格納するかを 1 ページで説明します。 `?p` など、結論が未知であるだけの補題が特別な注意を必要とする理由と、`↔` で検索が何を行うかを述べてください。
:::

::: exercise exr:srch-history {level=4 source=mathlib2020}
2020 年の Mathlib に関する論文では、Lean 3 の一部の検索戦術では、成功した検索の痕跡が報告され、呼び出し自体が置き換えられる可能性があると述べられています。その一節を読んでください。次に、それを Lean 4 で `exact?`、`apply?`、`simp?` が出力するものと比較し、それ自体を置き換える呼び出しのゲインと制限について 1 ページ書きます。
:::
