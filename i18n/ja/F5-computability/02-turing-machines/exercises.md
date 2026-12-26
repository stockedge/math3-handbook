---
title: 演習
---

::: exercise exr:turm-succ-trace {level=1}
@eq:turm-succ のマシン Succ を $111$ と $1000$ で実行します。各実行を構成 $u\,q\,v$ のリストとして書き込み、@prop:turm-binary-successor に対してステップ数を確認します。
:::

::: exercise exr:turm-erase {level=1}
Erase マシンには、$q_0, 0 \mapsto \sqcup, \mathrm{R}, q_0$、$q_0, 1 \mapsto \sqcup, \mathrm{R}, q_0$、および $q_0, \sqcup \mapsto \sqcup, \mathrm{R}, h$ の行があります。 @def:turm-computable の意味では、どの関数 $\{ 0, 1 \}^* \to \{ 0, 1 \}^*$ が計算されますか? $n$ という長さのワードに何ステップかかりますか?
:::

::: exercise exr:turm-add-proof {level=2}
入力 $1^x \sqcup 1^y$ 上の @fig:turm-trace のマシン Add が、$2x + 2y + 4$ が先頭から $1^{x + y}$ でステップし、1 つおきのセルが空白になった後に停止することを証明します。入力が単一の空白である $x = y = 0$ の場合も扱います。
:::

::: exercise exr:turm-shift {level=2}
$\{ 0, 1 \}$ 上に、単語 $w = a_0 \cdots a_{n - 1}$ を 1 セル右にシフトするマシンを作成します。セル $0$ とセル $j + 1$ の $a_j$ に空白を書き込み、セル $1$ の先頭で停止する必要があります。その歩数を数えてください。これは、@alg:turm-from-regm が $\mathrm{inc}$ に使用するシフトです。
:::

::: exercise exr:turm-copy-count {level=2}
長さ $n$ のワード $w$ 上の @fig:turm-copy のマシン コピーが、テープ上の $w \sqcup w$ とセル $0$ 上のヘッドで $2(n + 1)^2$ ステップを実行した後に停止することを証明します。 1 つのシンボルを運ぶループのラウンドを数えてから、最後のウォークを数えます。
:::

::: exercise exr:turm-unary-binary {level=2}
1. $x = 0$ を $0$ として、$1^x$ を $x$ のバイナリ ワードに変換するマシンを作成します。 1 つの方法: 入力の左側にバイナリ カウンタを保持し、$1$ を消去するたびに、そのカウンタで Succ を実行します。
2. $x$ のバイナリ ワードを $1^x$ に戻すマシンを作成します。
3. $\mathbb{N}$ の部分関数が 2 進数でチューリング計算可能である場合とまったく同じように、単項でもチューリング計算可能であると結論付けます。
:::

::: exercise exr:turm-anbn {level=2}
Pal の場合と同様に、答えが $1$ または $0$ になるように、$\{ a, b \}$ ではなく集合 $\{ a^n b^n : n \ge 0 \}$ を決定するマシンを書きます。それが正しいことを証明し、$a^n b^n$ ではステップ数が $n^2$ のオーダーであることを示します。パッケージのマシン AnBn は $2n^2 + 3n + 2$ ステップを実行します。これは自分のマシンまたはパッケージで確認してください。
:::

::: exercise exr:turm-bounded-space {level=2}
$M$ をマシン、$w$ を長さ $n$ のワードとします。 $w$ 上で $M$ を実行しても、セル $-c, \dots, n + c$ の外にヘッドが移動しないと仮定します。

1. 実行が $|Q| \cdot (n + 2c + 1) \cdot |\Gamma|^{n + 2c + 1}$ ステップ内で停止するか、停止しないことを示します。
2. 特定のセル内に留まる実行が停止するかどうかを決定できると推測します。なぜこれですべての走行の停止が決定されないのでしょうか?
:::

::: exercise exr:turm-regm-input {level=2}
$d = 2$ を例に挙げます。@thm:turm-regm-simulates のように、$\sqcup$ の場合は $0$、$1$ の場合は $1$ になります。

1. 入力 $2, 1$、ワード $11 \sqcup 1$ の加算の開始について $L$ および $R$ を計算します。
2. $L$ と $R$ に @eq:turm-move-numbers で追加の最初の 3 ステップを実行し、@fig:turm-trace のテープ上の各ペアを確認します。
:::

::: exercise exr:turm-two-tapes-copy {level=2}
$w$ を $1$ のテープ $O(n)$ ステップで $w \sqcup w$ に変換する 2 つのテープを備えたマシンを書き込みます (ここで、$n = |w|$)。 @eq:turm-square-bound によってシミュレーションのステップを 1 つのテープにバインドし、コピーの $2(n + 1)^2$ ステップと比較します。
:::

::: exercise exr:turm-beaver-bounds {level=2}
1. すべての $n \ge 1$ について、$n$ ステップの後に空のテープ上で停止し、$n$ ステップを残す $n$ 状態のマシンを書き込みます。 $\Sigma(n) \ge n$ と $S(n) \ge n$ と結論付けます。
2. $S(n + 1) \ge S(n) + 1$ を表示します。
:::

::: exercise exr:turm-two-symbols-proof {level=3}
すべてのチューリング計算可能な部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ が、テープ アルファベット $\{ \sqcup, 1 \}$ を持つマシンによって計算されることを証明します。 @thm:turm-equivalence を使用し、@alg:turm-from-regm と同様にレジスタ プログラムをコンパイルしますが、$R_i$ をブロック $1^{r_i + 1}$ として保持し、2 つのブロックの間に 1 つのブランクを入れ、$\$ZZQ7QXZ\#$ を入れません。

1. マシンはどのようにしてレジスタの終わりを見つけ、$\mathrm{inc}$ と $\mathrm{dec}$ を実行するのでしょうか?
2. 一部の $x_i$ が $0$ である可能性がある入力 $1^{x_1} \sqcup \cdots \sqcup 1^{x_k}$ からブロックをどのようにセットアップして、2 つのブランクが隣り合うようにするのでしょうか?
:::

::: exercise exr:turm-simulates-regm-steps {level=3}
$P$ を、$t$ ステップの後に $x_1, \dots, x_k$ での実行が停止するレジスタ $R_0, \dots, R_m$ を持つプログラムとする。 @alg:turm-from-regm の $M_P$ のテープにはブランク以外の $x_1 + \cdots + x_k + t + m + 2$ を超えるシンボルが決して含まれていないこと、および停止するまでの $M_P$ のステップが $(t + 1)(x_1 + \cdots + x_k + t + m + 1)$ のオーダーであることを示します。
:::

::: exercise exr:turm-minsky {level=3}
@prop:turm-two-countersの証明を記入してください。

1. 1 つのスクラッチ レジスタ $B$ を使用して、「レジスタ $A$ に $p$ を乗算する」マクロを作成します。 「$p$ が $A$ を除算する場合は、$A$ を $p$ で除算して続行します。そうでない場合は、$A$ を変更せずにそのままにして、$k$ 行に進みます」というマクロを作成します。剰余はレジスタではなく行番号に保持します。
2. スケッチのように、レジスタ $R_0, \dots, R_m$ を持つプログラムを 2 つのレジスタを持つプログラムに変換し、それが $N = 2^{r_0} 3^{r_1} \cdots p_m^{r_m}$ を維持することをステップの帰納法によって証明します。
3. $2^x$ を $3^x$ に変える開始と、$N$ を $2^{r_0}$ に変える終わりを書きます。
:::

::: exercise exr:turm-turing1937 {level=4 source=turing1937}
Turing の論文 [@turing1937] のセクション 1 から 3 を読んでください。

1. チューリングの最初のマシンは、空のテープに $0 \sqcup 1 \sqcup 0 \sqcup 1 \cdots$ を印刷し、決して停止しません。 @def:turm-machine の形式でテーブルを作成し、時空図の最初の行を描画します。
2. チューリングは、1 つおきのセル (「F スクエア」) にのみシンボルを書き込み、それらの間のセルをマークに使用します。なぜ？この章のどのマシンが同じようにマークを使用しますか?
3. チューリングは、無限に多くの $0$ と $1$ を出力するマシンをサークル フリーと呼び、サークル フリー マシンが 2 進数を出力する場合、計算可能な実数と呼びます。この章では、マシンは停止することで値を計算します。 $1^n$ から $n$ 番目の桁を計算するこの章のマシンを、チューリングの意味でのサークルフリー マシンに変える方法、そして逆に、そのチューリングを使用して、一度印刷された数字を決して消去する方法を示します。
:::

::: exercise exr:turm-minsky1961 {level=4 source=minsky1961}
Post のタグ [@minsky1961] の問題に関する Minsky の論文を読んでください。

1. 2 つのカウンターが任意のチューリング マシンをシミュレートするというステートメントを見つけて、そのコーディングを @prop:turm-two-counters のコーディングと比較します。
2. ミンスキーはその結果を利用して、タグの問題が解決できないことを示しています。タグの問題を述べ、停止問題からの削減が何をしなければならないかを述べます。第 7 章では、そのような削減について定義します。
:::

::: exercise exr:turm-compute {level=2 compute=true}
Go パッケージ `examples/F5/tm` を `examples` の `go test ./F5/tm` とともに使用するか、独自のシミュレーターを使用します。

1. 長さが $10$ 以下のすべてのワードについて、@sec:turm-machine で示される Add と、@sec:turm-examples で示される Succ、Copy、および Pal のステップ数を確認します。
2. $n = 1, 2, 3$ に対して `Search(n, 50)` を実行し、@sec:turm-busy-beaver の下限を確認します。チャンピオンを走らせ、`Diagram` で時空図を描きます。
3. `FromRegm` で Mult をコンパイルし、いくつかの入力の状態とステップをカウントし、第 1 章の Mult のステップと比較します。
:::

::: exercise exr:turm-lean {level=2 lean=true}
Mathlib は、テープを `Turing.Tape Γ` として、方向を `Turing.Dir` として、移動を `Turing.Tape.move` として定義します。 Lean で、補題 `Turing.Tape.move_left_right` を使用して、左に移動してから右に移動すると同じテープが返され、右に移動してから左に移動しても同様であることを証明します。 `Turing.Tape` と @def:turm-configuration のテープを比較してください。どこがヘッドで、どこがブランクですか?
:::

::: lean exr:turm-lean
:::
