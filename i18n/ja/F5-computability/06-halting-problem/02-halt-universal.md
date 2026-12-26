---
title: ユニバーサルプログラム
---

コンピュータは、メモリからデータとして読み取ったプログラムを実行します。チューリングは 1936 年 [@turing1937] でこれを目にしました。つまり、1 台のマシンにテーブルが与えられれば、1 台のマシンがすべてのマシンの作業を実行できるということです。このセクションでは、最初は第 4 章の通常形式から、次にインタープリタとして、レジスタ マシン用のプログラムを構築します。

::: definition def:halt-universal (ユニバーサル機能、ユニバーサルプログラム)
$k \ge 1$ の場合、$k$ 引数の **ユニバーサル関数** は部分関数です
$$ \Phi_k(e, x_1, \dots, x_k) \simeq \varphi^{(k)}_e(x_1, \dots, x_k). $$
$\Phi_k$ を計算するプログラムは *ユニバーサル プログラム* です。 $\Phi_1$ を $\Phi$ と書きます。
:::

::: lean def:halt-universal
:::

::: theorem thm:halt-universal (ユニバーサル関数は計算可能です)
各 $k \ge 1$ に対して、ユニバーサル関数 $\Phi_k$ が計算可能です。したがって、$e$ と $x \in \mathbb{N}^k$ が与えられた場合、$P_e$ が $x$ で停止するときに正確に停止し、同じ出力で停止するプログラム $U_k$ が 1 つあります。
:::

::: proof
@thm:murec-normal-form、$\Phi_k(e, x) \simeq U(\mu s \, [\, T_k(e, x, s) \,])$、$T_k$ および $U$ プリミティブ再帰による。この出力関数 $U$ はプログラム $U_k$ ではありません。右側は、$(e, x)$ の原始帰納関数から合成と 1 つの最小化によって構築されているため、$k + 1$ 引数 (@def:murec-partial-recursive) の部分再帰関数です。 @thm:murec-recursive-computable により計算可能です。
:::

::: lean thm:halt-universal
:::

ユニバーサル プログラムは、コンピューターと同様に、1 つの命令を次々に実行することもできます。

## 通訳

$P_e$ のレジスタ $R_0, R_1, \dots$ は、$0$ 以外の有限個の数値を保持するため、インタプリタはそれらをすべて 1 つの数値に保持します。
$$ G = 2^{R_0} \, 3^{R_1} \, 5^{R_2} \cdots = \prod_{r \ge 0} p_{r + 1}^{R_r}, $$ {#eq:halt-registers}
@exr:rgm-nth-prime と同様に $p_1 = 2$ から数えた素数を、第 3 章より 1 つ後ろに置きます。一意の因数分解により、$G$ がレジスタを決定します。命令 $\mathrm{inc}(r)$ は、$G$ に $p_{r + 1}$ を乗算し、$p_{r + 1}$ が $G$ を除算するときと正確に $R_r > 0$ を乗算します。この場合、$\mathrm{dec}(r, j)$ は $G$ を $p_{r + 1}$ で除算します。

::: algorithm alg:halt-universal (ユニバーサルプログラム)
1. 入力: $e$ および $x_1, \dots, x_k$; $G \leftarrow p_2^{x_1} \cdots p_{k + 1}^{x_k}$; $\ell \leftarrow 1$
2. フェッチ: $c \leftarrow \operatorname{entry}(e, \ell)$; $c = 0$ の場合、$2$ の指数を $G$ で返します。
3. $c$ が奇数の場合: $r \leftarrow (c - 1)/2$; $G \leftarrow G \cdot p_{r + 1}$; $\ell \leftarrow \ell + 1$; 2に行く
4. それ以外の場合は $(r, j) \leftarrow (\pi_1(\tfrac{c - 2}{2}), \pi_2(\tfrac{c - 2}{2}))$。 $p_{r + 1}$ が $G$ を除算する場合は、$G \leftarrow G / p_{r + 1}$ と $\ell \leftarrow \ell + 1$、それ以外の場合は $\ell \leftarrow j$。 2に行く
:::

ステップ 2 では、$\ell = 0$ または $\ell$ が $e$ (@thm:rgm-sequence-coding) の長さより大きい場合、その $\operatorname{entry}(e, \ell) = 0$ を使用します。したがって、1 つのテストで、実行が停止する 3 つの方法、つまり $\mathrm{halt}$ (その番号は $0$) で、もう 1 つは $1$ より下の命令番号または終了を超えたところで、ということをカバーします。 @fig:halt-universal はループを描画します。その各ラウンドは $P_e$ の 1 ステップを実行するため、インタプリタは実行の各ステップごとに 1 ラウンドを実行し、さらに 1 ラウンドで $0$ をフェッチします。

::: figure fig:halt-universal {fig=f5-halt-universal width=1.0}
ループとしてのユニバーサル プログラム。命令がレジスタと命令番号を変更するため、命令 $\ell$ の番号 $c$ を $e$ からフェッチし、デコードして、$G$ と $\ell$ を変更します。 $0$ のフェッチによってループが終了し、出力 $R_0$ が $G$ の $2$ の指数として読み取られます。
:::

::: proof (@thm:halt-universal のインタープリターによる)
@alg:halt-universal の各行は第 1 章のマクロです。 @sec:rgm-coding と @sec:rgm-computable のプログラムは $\operatorname{entry}$、$\pi_1$、$\pi_2$、積と商を計算し、@exr:rgm-nth-prime は $n$ 番目の素数を計算します。各テストは、Rem の呼び出しに続いて $\mathrm{dec}$ を呼び出します。 @prop:rgm-macro により、マクロ プログラムはプレーン レジスタ プログラムに拡張されます。 $t$ での帰納法により、ラウンド $t$ の後、ペア $(\ell, G)$ は、$x$ での $P_e$ の実行の構成 $c_t$ の命令番号とコード @eq:halt-registers になります。したがって、実行が停止するとループは正確に終了し、$R_0 = \varphi^{(k)}_e(x)$ が $2$ の指数になります。
:::

Go 関数 `UniversalTrace` は大きな整数に対して @alg:halt-universal を実行し、@fig:halt-universal-trace は入力 $1, 1$ を使用して加算で実行します。パッケージのテストでは、すべての $e < 3000$ および $x \le 3$ に対する $P_e$ の直接実行と比較されます。関数 `UniversalMacro` はインタープリタをマクロ プログラムとして書き込み、その拡張 $U_1$ には $1234$ 命令と $137$ レジスタがあります。遅いです。$P_{24}$ では、$x$ の符号を最大 $2$ ステップで計算しますが、$U_1$ は $x = 3$ に対して $6460$ ステップを実行します。

::: figure fig:halt-universal-trace {fig=f5-halt-universal-trace width=1.0}
$1, 1$ で Add を実行するインタープリター。各行は 1 ラウンドです: 命令番号 $\ell$、$e$ からフェッチされた番号 $c$、コード化された命令、および命令の前の $G$ ($G$ がコード化するレジスタ $R_0, R_1, R_2$)。 Add の実行には $8$ ステップかかります。 9 ラウンド目は $c = 0$ をフェッチし、$G = 4$ の $2$ の指数である $2$ を返します。
:::

## 万能チューリング機械

**ユニバーサル チューリング マシン** は、ユニバーサル関数を計算するチューリング マシンです。入力 $1^e \sqcup 1^x$ では、$\varphi_e(x) \downarrow$ のときに正確に停止し、出力 $\varphi_e(x)$ で停止します。 @thm:turm-equivalence によって、$U_1$ は 1 つを与えます。チューリングは、テープ [@turing1937] に実行されるテーブルを書き込んで、万能マシンを直接構築しました。

Mathlib は @thm:halt-universal を `Nat.Partrec.Code.eval_part : Partrec₂ Nat.Partrec.Code.eval` と記述します。コードと入力の関数であるコードの評価自体が部分帰納的です。

::: check chk:halt-universal
1. レジスタ $R_0 = 2$、$R_1 = 0$、$R_2 = 1$ の $G$ とは何ですか? $G = 90$ はどのレジスタをコーディングしますか?
2. インタプリタは $c = 24$ をフェッチします。それはどの命令ですか? $G = 10$ の場合、インタプリタは何をしますか?
3. インタプリタは、$t$ ステップ実行して停止するプログラムを何回ラウンドしますか?
:::
