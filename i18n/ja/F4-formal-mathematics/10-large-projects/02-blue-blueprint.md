---
title: 青写真
---

セクション 9.1 では、章の記述をグラフとして描画し、1 つのファイルの順序を選択しました。多くの人が参加するプロジェクトには同じグラフが必要ですが、全員が読んで変更でき、各瞬間に何が行われたかを示す形式である必要があります。この形が設計図です。

## ブループリントと依存関係グラフ

::: definition def:blue-blueprint (Blueprint) {lean="none: a document about a Lean project, not a Lean object"}
形式化の **青写真** は、作業をノードに分割する数学的言語のテキストです。各ノードは、ラベルが付いた定義またはステートメントです。ノードは、それを形式化するLean名、そのステートメントが使用するノードのラベル、およびその証明が使用するノードのラベルを与えます。ノードは 2 つのマークを保持できます。1 つはそのステートメントがLeanである場合、もう 1 つはその証明がLeanである場合です。
:::

ブループリントとは、ジャーナルが印刷するものよりも多くの、校正刷りが多くの短い補題に切り分けられた論文です。各補題は、1 人が数日で対応できるほど小さいものにする必要があります。ブループリントはLeanコードの前に書かれ、作業が進むにつれて変更されます。

::: definition def:blue-dependency-graph (Dependency graph) {lean="none: a graph built from a document, not a Lean object"}
ブループリントの **依存関係グラフ** は、$v$ のステートメントまたは証明が $u$ を使用する場合、頂点がノードである有向グラフで、$u$ から $v$ までの円弧を持ちます。ブループリントが健全であるのは、その依存関係グラフに有向サイクルがない場合のみです。
:::

サイクルとは、あるノードが他のノードのチェーンを通じて独自の証明で使用されることを意味します。 D3 (@def:dig-topological-order) を思い出してください。サイクルのない有向グラフには位相順序、つまり各アークが進む頂点の順序があります。ここで、このような順序では、各ノードが使用するすべてのノードの後に​​リストされます。 1 人がこの順序でプロジェクト全体を実行し、プロジェクトのファイルがそれに従うことができます。

## ノードの状態

この章では、ノードは 4 つの状態のいずれかになります。証明がLeanにあるとき、それは*証明*されます。ステートメントがLeanであるかどうかに関係なく、それが証明されておらず、使用するすべてのノードが証明されている場合、それは *準備完了* です。準備ができていない場合は「記載」されますが、その記載はLeanです。それ以外の場合は *待機*します。 @fig:blue-colours は、本書の 4 つの州を色で示しています。

::: figure fig:blue-colours {fig=f4-blue-colours width=1.0}
ノードの 4 つの状態。灰色: ノードは使用するノードを待機します。青: 使用するすべてのノードが証明されているため、作業を開始できます。ティールのアウトライン: そのステートメントはLeanですが、まだ準備ができていません。ティールフィル: その証拠はLeanにあります。
:::

Patrick Massot のツール `leanblueprint` は、LaTeX ファイル [@massot2021] からブループリントを構築します。そのコマンド `leanblueprint web` はグラフを含む Web ページを作成し、`leanblueprint pdf` は PDF を作成し、`leanblueprint checkdecls` はブループリントの各Lean名が存在することを確認します。 LaTeX ファイルでは、ノードはいくつかの追加コマンドを含む定理です。これは、F1 のブループリント内のユークリッドの補題 (@thm:euclid-lemma) のノードです。

```latex
\begin{lemma}[Euclid's lemma]\label{thm:euclid-lemma}
  \lean{Nat.Prime.dvd_mul} \leanok \uses{def:prime}
  If a prime $p$ divides $ab$, then $p \mid a$ or $p \mid b$.
\end{lemma}
\begin{proof}
  \leanok \uses{lem:div-coprime-divides}
  If $p \nmid a$, then $p$ and $a$ are coprime. Cancel $a$.
\end{proof}
```

コマンド `\lean` は、Lean宣言に名前を付けます。ステートメント内の `\leanok` はステートメントがLeanであることを示し、証明の 1 つは証明がLeanであることを示します。コマンド `\uses` は、アークをノードにリストします。 `leanblueprint` のグラフには、私たちのグラフよりも多くの色があります。その主な違いは、証明が使用するノードが証明されているのではなく、*宣言されている*場合に、証明準備完了を呼び出すことです。 Lean では、証明が `sorry` である補題を使用できるため、その下の補題が完了する前に証明の作業を開始できます。

## フロンティア

準備が整ったノードが作業のフロンティアを形成します。 2 つの Ready ノードが相互に使用することはないため、2 人が同時に作業できます。多少の仕事は残っているものの、フロンティアが空になることはありません。

::: proposition prop:blue-ready-nodes (Ready nodes) {lean="none: a fact about finite graphs; Exercise exr:blue-ready-lean formalizes it"}
$G$ をサイクルのない有限有向グラフとし、$D$ を頂点のセット、つまり完了したノードとします。頂点が $D$ になく、そのすべての先行要素が $D$ にある場合、頂点は準備完了です。その場合、準備が完了した 2 つの頂点を結合する円弧は存在しません。 $D$ が頂点セット全体ではない場合は、いくつかの頂点が準備できています。
:::

::: proof
$u \to v$ が円弧で、$v$ の準備ができている場合は、$u \in D$ になるため、$u$ の準備ができていません。 2 番目のクレームでは、任意の頂点 $v_0 \notin D$ から開始します。 $v_0$ の準備ができていない場合は、以前の $v_1 \notin D$ があります。 $v_1$ の準備ができていない場合は、先行する $v_2 \notin D$ が存在します。頂点が繰り返されるとサイクルが終了するため、頂点 $v_0, v_1, v_2, \dots$ は異なります。グラフは有限であるため、ウォークは準備ができた頂点で停止します。
:::

そのため、健全な青写真を持つプロジェクトが行き詰ることはありません。すべてのノードが完了するまで、毎日、各ワーカーは準備完了のノードを取得できます。次のアルゴリズムは、各ノードに 1 日かかる場合の $k$ ワーカーのこの作業を計画します。

::: algorithm alg:blue-frontier (青写真に基づいて作業を計画する)
1. 依存関係グラフ $G$ とワーカー数 $k$ が与えられた場合
2. $G$ のトポロジー順序を見つけます。何もない場合は、サイクルを報告して停止します
3. 各ノード $v$ について、$h(v)$ を $v$ から始まる最長パス上のノードの数とします。
4. $D$ を空にしてください
5. 一方、$D$ は $G$ のすべてではありません
6. | $F$ を、大きいものから小さいものまで $h$ で並べ替えた準備完了ノードのセットとする
7. |ワーカーは $F$ の最初の $k$ ノードを取得し、これらは 1 日の終わりに $D$ に結合します。
:::

プログラム `examples/F4/blueprint` は Go でこれを実行します。計画のフロンティアと一日はこのセリフです。

```go file=examples/F4/blueprint/blueprint.go region=frontier
// Ready returns the frontier: the nodes that are not done and whose uses are all done, in the order of the file.
func Ready(g *Graph, done map[string]bool) []string {
    var front []string
    for _, v := range g.Nodes {
        if done[v] {
            continue
        }
        ok := true
        for _, u := range g.Uses[v] {
            ok = ok && done[u]
        }
        if ok {
            front = append(front, v)
        }
    }
    return front
}

// Simulate gives the work to k workers. Each day each worker takes one node of the frontier and proves it by the
// end of the day. The nodes with the longest chain of nodes above them go first. Simulate returns the nodes of each
// day; it assumes that the graph has no cycle.
func Simulate(g *Graph, k int) [][]string {
    height := Heights(g)
    done := map[string]bool{}
    var days [][]string
    for len(done) < len(g.Nodes) {
        front := Ready(g, done)
        sort.SliceStable(front, func(i, j int) bool { return height[front[i]] > height[front[j]] })
        if len(front) > k {
            front = front[:k]
        }
        for _, v := range front {
            done[v] = true
        }
        days = append(days, front)
    }
    return days
}
```

大きい $h$ を持つノードは長い作業チェーンを開始するため、最初に実行されます。 $G$ の最長パスは、ワーカーの数に関係なく、日数の下限です。 @fig:blue-frontier は、その証明に必要な F1 の 13 ノードを備えた算術基本定理 (@thm:fundamental-theorem-arithmetic) の青写真上のフロンティアを示します。最長のパスには 7 つのノードがあります。 1 人の作業員には 13 日、2 人には 8 日、3 人には 7 日が必要です。

::: figure fig:blue-frontier {fig=f4-blue-frontier width=1.0}
F1、第 7 章から第 9 章までの算術の基本定理の青写真。各ノードからそれを使用するノードまでの弧が描かれています。上: 2 人の労働者が 2 日間働いた後。下：4日後。破線はフロンティアです。その左側ではノードが証明されており、その上の青いノードは準備ができています。作業が進むにつれて右に移動していきます。
:::

::: check chk:blue-blueprint
1. @fig:blue-frontier で、一番上、どのノードが準備ができていますか?
2. なぜ健全な青写真にはサイクルがないのでしょうか?
3. ブループリントのノードは `leanblueprint` の色で準備ができていますが、この章の状態で待機することはできますか?例を挙げてみましょう。
:::
