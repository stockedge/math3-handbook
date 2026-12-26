---
title: 演習
---

Lean の演習では、この本のピン部分で Mathlib を使用します。 Go を使用した演習では、セクション 10.2 のプログラム `examples/F4/blueprint` を使用します。

::: exercise exr:blue-read-frontier {level=1}
セクション 10.2 の算術基本定理 (@fig:blue-frontier) のブループリントでは、ノード `def:divides`、`thm:well-ordering`、および `def:gcd` が証明されており、他のノードは証明されていません。どのノードが準備ができていますか?どのノードが何のために待機しているのでしょうか?
:::

::: exercise exr:blue-draw-short {level=1}
素数が無限に存在するというユークリッドの定理 (@thm:infinitely-many-primes) の設計図を、F1 からの証明とともに作成します。最大 6 つのノードを使用します。その依存関係グラフを描画し、トポロジカルな順序を与えます。
:::

::: exercise exr:blue-colours {level=1}
ブループリントのノードにはLeanのステートメントがありますが、証明はありません。 2 つのノードを使用します。そのうちの 1 つは証明されており、もう 1 つは Lean にステートメントがありますが、証明はありません。この章のノードはどの状態にありますか? `leanblueprint` ルールの下でその証明の作業を開始できるでしょうか?
:::

::: exercise exr:blue-history-order {level=1}
これらを時系列に並べて、それぞれの証明系を与えます。リスト: 奇数次定理、ランダウの *Grundlagen*、液体テンソル実験、4 色定理、フライスペック、および PFR 予想。それぞれについて、正式な証明が完了した年を取得します。
:::

::: exercise exr:blue-write-chapter {level=2}
第 9 章のブループリントの 3 つのノードを、LaTeX 形式の `leanblueprint` で記述します。順位ヌルリティ定理 (@thm:fla-rank-nullity)、@thm:fla-kernel-injective の基準、演算子の帰結である @cor:fla-injective-iff-surjective です。 `\lean` では、Mathlib 名 `LinearMap.finrank_range_add_finrank_ker`、`LinearMap.ker_eq_bot`、および `LinearMap.injective_iff_surjective` を使用します。各証明にはどの `\uses` が必要ですか?
:::

::: exercise exr:blue-orders {level=2}
ブループリントには 5 つのノード $a, b, c, d, e$ があります。ノード $b$ は $a$ を使用し、ノード $c$ は $a$ を使用し、ノード $d$ は $b$ および $c$ を使用し、$e$ は何も使用しません。位相次数はいくつありますか? $e$ で始まるものをリストします。
:::

::: exercise exr:blue-workers-bound {level=2}
ブループリントには $n$ ノードがあり、その最長パスには $L$ ノードがあります。各ノードには 1 人のワーカーが 1 日かかります。 $k$ 労働者には少なくとも $\max(L, \lceil n/k \rceil)$ 日が必要であることを証明します。セクション 10.4 の PFR グラフの日数に対する境界を、$n = 94$、$L = 17$、$k = 2$、$4$、$8$ で確認します。
:::

::: exercise exr:blue-eight-days {level=3}
最長のパスには 7 つのノードがありますが、セクション 10.2 の算術基本定理の青写真を 2 人の作業者が 7 日で完成させることはできないことを証明してください。したがって、8日間のプログラムの計画が最適です。
:::

::: exercise exr:blue-leanblueprint-ready {level=2}
ゼロ日目に、誰かがLeanの算術基本定理の青写真の 13 ノードすべてを、その証明として `sorry` とともに記述します。 `leanblueprint` のルールでは、どの証明を開始できますか?では、作業員 2 人で何日かかるでしょうか?これが @exr:blue-workers-bound と矛盾しないのはなぜですか?
:::

::: exercise exr:blue-frontier-run {level=2 compute=true}
`examples/F4/blueprint` のテストを `go test` で実行します。次に、PFR グラフのすべての準備完了ノードをラウンドごとに一度に証明し、各フロンティアのサイズを出力するテストを作成します。ラウンドは何回ありますか?なぜこの数字が最長パスの長さになるのでしょうか?
:::

::: exercise exr:blue-ready-lean {level=3 lean=true}
準備ができたノードに関する命題である @prop:blue-ready-nodes を形式化します。ノードのタイプ `α`、アークのリレーション `uses : α → α → Prop`、およびセット `done : Set α` を考えます。 `Ready uses done b` を定義します。 2 つの Ready ノードが相互に使用しないことを証明します。次に、`α` が有限で、`uses` にサイクルがなく、一部のノードが完了していないときに、一部のノードが準備完了であることを証明します。 `Relation.TransGen` にはサイクルがないとします。
:::

::: exercise exr:blue-two-nodes {level=3 lean=true}
Leanのセクション 10.2 のブループリントの 2 つのノードを整数で証明します。最初の `lem:div-coprime-divides`: `IsCoprime a b` と `a ∣ b * c` の場合は、`a ∣ c`。 `IsCoprime` の定義のみを使用してください。次に、最初の補題と `Irreducible.coprime_iff_not_dvd` を使用した既約 `p : ℤ` のユークリッドの補題。
:::

::: exercise exr:blue-kepler {level=4 source=hales2017}
Flyspeck [@hales2017] に関する論文の紹介をお読みください。 1998 年の証明のどの部分が計算でしたか?プロジェクトはそれぞれをどのようにチェックしたのでしょうか?また、なぜ 2 つの証明システムを使用したのでしょうか?論文にはプロジェクトにかかった時間について何と書いてありますか?
:::

::: exercise exr:blue-lte-lessons {level=4 source=commelin2024}
液体テンソル実験 [@commelin2024] に関する Commelin と Topaz の論文を読んでください。抽象化境界とは何ですか?また、抽象化境界で記述される仕様によって推進される開発とは何ですか?それぞれの例については、本書の第 9 章を参照してください。
:::
