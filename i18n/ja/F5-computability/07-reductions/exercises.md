---
title: 演習
---

::: exercise exr:rice-index-sets {level=1}
$\{ e : \varphi_e(3) = 5 \}$、$\{ e : P_e \text{ has } 10 \text{ instructions} \}$、$\{ e : W_e \text{ is finite} \}$ のどれがインデックス セットですか?どちらが決定可能ですか？
:::

::: exercise exr:rice-pcp-small {level=1}
$\frac{1}{111}, \frac{10111}{10}, \frac{10}{0}$ の一致を検索します。 $\frac{ab}{aba}, \frac{ba}{b}$ に一致するものがないことを示します。
:::

::: exercise exr:rice-decidable-reduces {level=1}
$A$ を決定可能とし、$\emptyset \ne B \ne \mathbb{N}$ とします。 $A \le_m B$ を表示します。 $A \le_m K$ と結論付けます。
:::

::: exercise exr:rice-one-matrix {level=2}
単一の $3 \times 3$ 行列 $A$ の死亡率が決定可能であることを示します。つまり、$A^3 = 0$ のとき、ある $k$ に対して $A^k = 0$ となります。
:::

::: exercise exr:rice-constant {level=2}
$\{ e : \varphi_e \text{ is total and constant} \}$ が決定不可能であることを 2 回証明します。1 回目は @sec:rice-programs の関数 $g$ を使用し、もう 1 回は @thm:rice-rice を使用します。
:::

::: exercise exr:rice-pcp-bound {level=2}
計算可能な合計 $b$ にはこの特性がないことを示します。$n$ 文字で書かれた、一致するポスト対応問題のすべてのインスタンスには、最大 $b(n)$ ドミノの一致があります。
:::

::: exercise exr:rice-semi-thue {level=2}
Post の議論を使わずに、「$x \Rightarrow^* y$ ですか?」という質問を示します。半木曜システムの場合は決定できません。
:::

::: exercise exr:rice-satisfiable {level=2}
一次文にモデルがあるかどうかを決定するプログラムはなく、モデルを持つ文をリストするプログラムもないことを示します。 @thm:rice-church および @prop:henk-listable を使用します。
:::

::: exercise exr:rice-k-complete {level=3}
$a$ を $A = W_a$ とします。 $A \le_1 K$ を表示します。 @prop:rice-k-k0 のように s-m-n 定理を使用します。
:::

::: exercise exr:rice-rice1953 {level=4 source=rice1953}
ライスは、集合のクラス $\mathcal{C}$ に対する定理を述べました。つまり、集合 $\{ e : W_e \in \mathcal{C} \}$ は、$\emptyset$ または $\mathbb{N}$ である場合にのみ決定可能です。 @thm:rice-rice からこれを推測します。次に、証明により $K \le_1 \mathbb{N} \setminus \{ e : W_e \in \mathcal{C} \}$ が得られるクラス $\mathcal{C}$ を与えます。
:::

::: exercise exr:rice-post1946 {level=4 source=post1946}
ポストはドミノの定理を 2 つの文字で証明しました。 @thm:rice-pcp からこれを推測します。文字 $c_1, \dots, c_m$ を単語 $0 1^i$ としてコード化し、コード化されたインスタンスが古いインスタンスと正確に一致することを示します。
:::

::: exercise exr:rice-compute {level=2 compute=true}
パッケージ `examples/F5/reduce` を使用します。

1. @fig:rice-pcp のインスタンスと、$30$ の境界を持つ最初の 3 つのドミノで `Search` を実行します。
2. ブランク テープ上に 2 つの状態を持つビジー ビーバーの `FromTM` をビルドします。 $18$ ドミノがあること、および最初のドミノが修正された `Search` が $35$ ドミノの一致を見つけることを確認します。文字 $\#$ でその単語を切り取り、ブロックを実行のトレースと比較します。
3. `ToPCP`を適用して再度検索してください。マッチにはドミノと文字が何個ありますか?
4. $[A]$から`ThueFromTM`で`Derive`を実行し、歩数をカウントします。
:::

::: exercise exr:rice-lean {level=2 lean=true}
「コードは入力 $0$ に対して $0$ を返す」というプロパティが計算可能ではないことを Lean で証明します: `¬ComputablePred fun c : Nat.Partrec.Code => (0 : ℕ) ∈ c.eval 0`。 `ComputablePred.rice₂` はコード `Code.zero` および `Code.succ` とともに使用します。
:::

::: lean exr:rice-lean
:::
