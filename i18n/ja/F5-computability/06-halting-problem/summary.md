---
title: 概要
---

- 計算可能な $f$ のインデックスは、$\varphi^{(k)}_e = f$ を持つ数値 $e$ であり、$W_e$ は $\varphi_e$ (@def:halt-index、@fig:halt-numbering) のドメインです。パディング補題は、$\varphi_{\operatorname{pad}(e)} = \varphi_e$ および $\operatorname{pad}(e) > e$ を含む基本的な再帰 $\operatorname{pad}$ を与えるため、すべての計算可能な関数は無限に多くのインデックス (@prop:halt-padding) を持ちます。
- ユニバーサル関数 $\Phi_k(e, x) \simeq \varphi^{(k)}_e(x)$ は計算可能です (@def:halt-universal、@thm:halt-universal)。インタプリタはレジスタを $G = 2^{R_0} 3^{R_1} 5^{R_2} \cdots$ に保持し、実行のステップごとに 1 ラウンドを実行します (@alg:halt-universal、@fig:halt-universal、@fig:halt-universal-trace)。
- s-m-n 定理: プリミティブ再帰 $s^m_n$ は、プログラムの最初の $m$ 入力 $\varphi^{(n)}_{s^m_n(e, a)}(y) \simeq \varphi^{(m + n)}_e(a, y)$ (@thm:halt-smn、@alg:halt-smn、@fig:halt-smn) を修正します。
- 停止集合 $K = \{ e : \varphi_e(e) \downarrow \}$ は、対角引数によっては決定できません。また、体積の最初の縮小 (@def:halt-halting-set、@thm:halt-halting、@prop:halt-pairs、@fig:halt-opening、@fig:halt-diagonal) によっても $K_0 = \{ \pi(e, x) : \varphi_e(x) \downarrow \}$ も決定できません。
- $K$ (@prop:halt-time-bound) では、合計計算可能な関数が実行時間を制限することはありません。ビジー ビーバー関数 $\Sigma$ は、最終的に計算可能な関数の合計 (@thm:halt-busy-beaver、@fig:halt-busy-beaver) を超えます。一部の部分計算可能関数には、全体の計算可能拡張がありません (@thm:halt-no-extension)。
- ダブテイルではすべての計算が順番に実行されるため、プログラムは $W_e$ と $K$ をリストしますが、$K$ (@alg:halt-dovetail、@prop:halt-dovetail、@fig:halt-dovetail) を決定するプログラムはありません。
- コンパイラと証明アシスタントは一部のプログラムを受け入れますが、残りのプログラムは拒否するかオープンのままにします。コラッツ問題は、1 つの未解決の停止問題 (@fig:halt-collatz) です。

|記号 |意味 |セクション |
| --- | --- | --- |
| $W_e$ | $\varphi_e$ のドメイン、$P_e$ が停止する入力のセット | |
| $\operatorname{pad}(e)$ | $P_e$ の数とそれに続く 1 つの $\mathrm{halt}$、同じ関数のインデックス | |
| $\Phi_k(e, x)$ | $k$ 引数のユニバーサル関数、$\varphi^{(k)}_e(x)$ | |
| $\Phi(e, x)$ | 1 つの引数のユニバーサル関数、$\Phi_1(e, x)$ | |
| $s^m_n(e, a)$ |最初の $m$ 入力が $a$ に固定された $P_e$ の数 | |
| $K$ |停止セット、$\varphi_e(e)$ が定義された数値 $e$ | |
| $K_0$ |ペアの停止セット、$\varphi_e(x)$ が定義された数値 $\pi(e, x)$ | |
