---
title: 演習
---

::: exercise exr:rgm-add-trace {level=1}
入力 $2, 4$ に対して @eq:rgm-add のプログラム Add を実行します。トレース全体を @fig:rgm-opening の形式でテーブルとして書き込み、@prop:rgm-add と比較してステップ数を確認します。
:::

::: exercise exr:rgm-double {level=1}
$x \mapsto 2x$ を計算するプログラムを作成します。 $x$ での実行の歩数をカウントし、そのカウントを帰納法によって証明します。
:::

::: exercise exr:rgm-empty-program {level=1}
命令のない空のプログラムは、@def:rgm-program の意味でのプログラムでしょうか?入力 $x$ に対して何を実行するのか、また 1 つの引数のどの部分関数を計算するのか?同じ関数を計算する他の 2 つのプログラムに名前を付けてください。
:::

::: exercise exr:rgm-monus-max-even {level=2}
次の関数を計算するプログラムを作成し、それぞれが機能する理由を説明してください。

1. 切り捨てられた減算 $x \mathbin{\dot -} y$。
2. 最大$\max(x, y)$。
3. 偶数のインジケーター機能。
:::

::: exercise exr:rgm-codes {level=2}
1. @def:inc-godel-number のように素数のべき乗によって、また @thm:rgm-sequence-coding のように反復ペアリングによってシーケンス $(1, 0, 2)$ のコードを計算します。
2. 反復ペアリングによってコード $3$、$5$、および $20$ を持つシーケンスはどれですか?
3. $10$ という数値が数列のない符号であることを素数のべき乗で示せ。
:::

::: exercise exr:rgm-squares {level=2}
完全平方集合 $\{ 0, 1, 4, 9, \dots \}$ が決定可能であることを証明します。それを決定するマクロ プログラムを説明し、その実行が停止する理由を説明します。
:::

::: exercise exr:rgm-halts-even {level=2}
$x$ が偶数のときに入力 $x$ で停止するプログラムを作成してください。次に、$x$ が $3$ の倍数のときに正確に停止するものを作成します。
:::

::: exercise exr:rgm-bounded {level=2}
$P$ をプログラム、$x$ を入力とします。

1. $x$ での $P$ の実行中に、すべてのレジスタが最大でも $B$ に留まるとします。実行が最大 $n(B + 1)^{m + 1}$ ステップ内で構成を停止または繰り返すことを示します。ここで、$n$ は命令の数、$R_0, \dots, R_m$ は実行が使用するレジスターです。
2. 命令 $\mathrm{inc}$ のないプログラムは、入力ごとに構成を停止または繰り返すと推測します。
3. 実行が停止したり構成が繰り返されたりしないプログラムと入力を与えてください。
:::

::: exercise exr:rgm-padding {level=2}
1 つの引数のすべての計算可能な関数が無限に多くのインデックスを持つことを示します。すべての $e$ に対して、$\varphi_{e'} = \varphi_e$ を含む無限に多くの $e'$ が存在します。
:::

::: exercise exr:rgm-pairing-proof {level=3}
@thm:rgm-pairing-computable を完全に証明してください。証明の中で、$\pi$ のマクロ プログラムが、3 行目から 5 行目のループの不変式によって、すべての $m, n$ に対して $\pi(m, n)$ を与えることを確認します。次に、$z$ の帰納法によって、UnpairFst が $z$ で $R_0 = \pi_1(z)$ および $R_2 = \pi_2(z)$ で停止することを証明します。
:::

::: exercise exr:rgm-sequence-proof {level=3}
@thm:rgm-sequence-coding を完全に証明してください。パート 3 では、$\operatorname{entry}(z, i)$ のマクロ プログラムを作成し、$i = 0$ または $i > \operatorname{lh}(z)$ の入力を含む、正しい値のすべての入力で停止することを証明します。
:::

::: exercise exr:rgm-closure-proof {level=3}
$P_A$ および $P_B$ を呼び出し、算術演算の代わりに $\mathrm{dec}$ を使用したテストを使用する明示的なマクロ プログラムを使用して、@thm:rgm-decidable-closure を証明します。次に、$A \subseteq \mathbb{N}^2$ が決定可能であれば、集合 $\{ x : (x, y) \in A \text{ for some } y \le x \}$ も決定可能であることを示します。
:::

::: exercise exr:rgm-nth-prime {level=3}
$p_1 = 2$、$p_2 = 3$、$p_3 = 5$、... を素数とし、$n \ge 1$ を $p(0) = 0$ および $p(n) = p_n$ とします。素数の指標のプログラムを呼び出すマクロ プログラムを使用して、$p$ が計算可能であることを証明します。プログラムが入力のたびに停止する理由を説明してください。
:::

::: exercise exr:rgm-search {level=3}
$f \colon \mathbb{N}^2 \to \mathbb{N}$ を計算可能な合計関数とし、$g(x)$ を $f(x, y) = 0$ を伴う最小の $y$ とし、そのような $y$ が存在しない場合は未定義とします。 $g$ が計算可能な部分関数であることを証明します。 $g$ が空の関数である $f$ と、$g(x) = \lfloor \sqrt{x} \rfloor$ である $f$ を与えます。
:::

::: exercise exr:rgm-lambek {level=4 source=lambek1961}
ランベック氏の論文「無限そろばんをプログラムする方法」[@lambek1961] では、そろばんにカウンターを備えたマシンが提供されています。

1. 論文を読み、その指示をリストアップします。 $\mathrm{inc}$、$\mathrm{dec}$、$\mathrm{halt}$とどう違うのですか?
2. ランベックはプログラムを図として描きます。彼の記法で @eq:rgm-mult のプログラム Mult を描きます。
3. Lambek は、彼のマシンが合成、再帰、検索によって定義されたクラス内のすべての関数を計算することを証明しました。この章の @prop:rgm-macro は彼の証明のどの段階を実行しますか?
:::

::: exercise exr:rgm-shepherdson {level=4 source=shepherdson1963}
Shepherdson と Sturgis は、「再帰関数の計算可能性」[@shepherdson1963] で無制限のレジスタ マシンを定義しています。

1. 最初のセクションを読んでください。彼らのマシンにはいくつかの命令セットがあります。私たちの命令に最も近いセットの各命令を $\mathrm{inc}$、$\mathrm{dec}$、および $\mathrm{halt}$ の上のマクロとして書き込み、私たちのそれぞれの命令をそれらの命令の上のマクロとして書き込みます。
2. 彼らは、数種類の命令を備えたマシンで十分であることを示しています。命令セットの削減と @alg:rgm-expand の拡張を比較してください。
3. レジスタ マシンが部分再帰関数を計算していることを示す結果はどれですか?この巻の第 4 章で同じことが証明されるのはどこですか?
:::

::: exercise exr:rgm-compute {level=2 compute=true}
Go パッケージ `examples/F5/regm` を `examples` の `go test ./F5/regm` とともに使用するか、独自のシミュレーターを使用します。

1. テキストの入力に対して Add、Mult、Monus、Div、および Rem を実行し、テキストに記載されているすべてのステップ数とすべての値を確認します。
2. $x, y \le 20$ で Mult の歩数をカウントし、@prop:rgm-mult の式を確認します。
3. $e = 0, \dots, 30$ のプログラム $P_e$ を `ProgramOf` でデコードし、1 つの引数の定数関数 $1$ を計算するプログラムを見つけます。
:::

::: exercise exr:rgm-lean {level=2 lean=true}
Mathlib コードのペアは `Nat.pair` と `Nat.unpair` です。 Lean で、補題 `Nat.unpair_pair` を使用して `Nat.unpair (Nat.pair 3 5) = (3, 5)` を証明し、`decide` を使用して `Nat.pair 3 5 = 28` を証明します。次に、`Nat.unpair_pair` と `Nat.pair_unpair` から、`Nat.pair` が全単射であることを証明します。
:::

::: lean exr:rgm-lean
:::
