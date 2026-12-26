---
title: 概要
---

- チューリングは、有限数の記号、有限数の精神状態、限定されたビュー、一度に 1 つの変更、および限定された動きを規則に従って計算する人を分析しました (@sec:turm-analysis、@fig:turm-machine)。残るのは、有限のテーブル、終わりのないテープ、および 1 つのヘッドを備えたマシンです。
- チューリング マシンには、空白の $\sqcup$、状態の有限セット、および部分遷移関数 $\delta(q, a) = (b, D, p)$ (@def:turm-machine) を含むテープ アルファベットがあります。構成 $u\,q\,v$ はヘッド以下のテープとセルの状態であり、$\delta$ が未定義の場所 (@def:turm-configuration、@alg:turm-run) で実行が停止します。マシンは、$1^{x_1} \sqcup \cdots \sqcup 1^{x_k}$ での実行が $f(x) \downarrow$ の時点で停止すると、$f$ を計算します。先頭から $1^{f(x)}$ があり、残りは空白 (@def:turm-computable、@fig:turm-trace) になります。
- 時空ダイアグラムは、行ごとに実行を描画します (@fig:turm-opening、@fig:turm-copy)。 Succ は、$2n + 2$ または $2n + 3$ ステップ (@eq:turm-succ、@prop:turm-binary-successor) でバイナリの $1$ を追加します。コピーは $2(n + 1)^2$ ステップかかり、パルは最大 $\frac{(n + 1)(n + 2)}{2} + 1$ ステップ (@prop:turm-palindromes、@fig:turm-state-diagram) で回文を決定します。
- 一方向テープ、2 つのシンボル、および複数のテープが同じ関数を計算します (@thm:turm-one-way、@prop:turm-two-symbols、@def:turm-multitape)。 1 つのテープは、$t$ ステップ (@alg:turm-multitape、@thm:turm-multitape、@fig:turm-multitape、@fig:turm-slowdown) ごとに $O((n + t)^2)$ ステップのコストで、トラックごとに $k$ テープをシミュレートします。
- チューリング マシンは、テープ上の単項レジスタを使用してレジスタ プログラムを実行します。登録プログラムは、テープをベース $d$ (@thm:turm-simulates-regm、@thm:turm-regm-simulates、@fig:turm-regm-on-tape、@fig:turm-tape-as-numbers) の 2 つの数値としてチューリング マシンを実行します。したがって、チューリング マシンとレジスタ マシンは同じ部分関数を計算し (@thm:turm-equivalence)、入力と出力をコーディングする場合は 2 つのレジスタで十分です (@prop:turm-two-counters)。
- $\Sigma(n)$ および $S(n)$ は、空のテープ (@def:turm-busy-beaver) で停止する $n$ 状態を持つマシンの最も多くの $1$ であり、最も多くのステップです。すべての $\bigl(4(n + 1)\bigr)^{2n}$ マシンを検索すると、下限が $\Sigma(3) = 6$、$S(3) = 21$ (@alg:turm-busy-beaver、@fig:turm-busy-beaver) になります。第 6 章では、$\Sigma$ が計算できないことを証明します。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\sqcup$ |テープの空白のシンボル | @sec:turm-machine |
| $\Sigma(n)$ | $n$ 状態のマシンが停止状態のままにするもののほとんど | |
| $S(n)$ | $n$ 状態のマシンが停止するまでに実行する最大のステップ数 | |
