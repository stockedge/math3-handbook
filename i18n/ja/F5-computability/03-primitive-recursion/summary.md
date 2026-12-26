---
title: 概要
---

- 初期関数は $\operatorname{zero}$、$\operatorname{succ}$、および射影 $\operatorname{proj}^k_i$ です。合成自体では、定数と関数 $x_i + c$ (@def:prec-initial、@sec:prec-initial) のみが得られます。
- プリミティブ再帰では、$h(x, 0) = f(x)$ および $h(x, y + 1) = g(x, y, h(x, y))$ を定義します。これは、$y$ 回実行されるループ (@def:prec-primitive-recursion、@eq:prec-schema、@fig:prec-schema) です。原始帰納関数は、合成と再帰によって構築された用語が示す関数です (@def:prec-primitive-recursive、@fig:prec-tree)。これらには、加算、乗算、累乗、階乗および切り捨て減算 (@prop:prec-arithmetic) が含まれ、合計および計算可能 (@alg:prec-eval、@thm:prec-computable) です。
- プリミティブな再帰述語は、接続詞、有界数量詞、ケースによる定義、および有界最小化 (@def:prec-bounded-minimization、@thm:prec-closure、@fig:prec-bounded) の下で閉じられます。第 1 章の素数、$p_n$、指数、およびシーケンスのコードは、原始帰納的 (@prop:prec-nth-prime、@prop:prec-coding) です。
- LOOP プログラムでは、各ループのパス数が開始時に固定されており、基本的な再帰関数 (@def:prec-loop-program、@alg:prec-loop、@thm:prec-loop、@fig:prec-loop) を正確に計算します。ループの深さによって成長が制限されます。
- 同時再帰と、以前のすべての値を使用する値の経過再帰は、クラス (@prop:prec-course-of-values) に残ります。
- アッカーマン-ピーター関数 $A$ は、入れ子になった再帰 (@def:prec-ackermann) によって定義されます。その行は、$n + 1$、$n + 2$、$2n + 3$、$2^{n + 3} - 3$、およびタワー (@fig:prec-growth) です。スタックを備えたプログラムがそれを計算します (@alg:prec-ackermann、@prop:prec-ackermann-computable、@fig:prec-ackermann-stack)。すべての基本再帰関数はある行 (@prop:prec-ackermann-monotone、@thm:prec-ackermann-dominates、@fig:prec-domination) の下にあるため、$n \mapsto A(n, n)$ は合計で計算可能ですが、基本再帰関数 (@thm:prec-ackermann-not-pr) ではありません。
- 項に番号を付けて対角線を変更すると、2 番目の関数 (@thm:prec-diagonal、@fig:prec-diagonal) が得られます。計算可能な合計関数のリストには、計算可能なすべての関数が含まれておらず、第 4 章の部分関数につながります。

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{zero}$、$\operatorname{succ}$ |ゼロ関数と後継関数 | |
| $\operatorname{proj}^k_i$ | $k$ 引数の $i$ 番目への射影 | |
| $g \circ (f_1, \dots, f_l)$ | $g$と$f_1, \dots, f_l$の合成 | |
| $\operatorname{Rec}(f, g)$、$\operatorname{Rec}(a, g)$ | $f$ または数値 $a$ からのプリミティブ再帰によって与えられる関数。ステップ $g$ | @sec:prec-recursion |
| $x \mathbin{\dot -} y$ |切り捨てられた減算、$x \ge y$ の場合は $x - y$、それ以外の場合は $0$ | |
| $\operatorname{sg}$、$\overline{\operatorname{sg}}$ |記号、$0$ の $0$、他の場所の $1$、および $1 \mathbin{\dot -} \operatorname{sg}$ | @sec:prec-recursion |
| $\chi_P$ |述語 $P$ | のインジケーター関数|
| $\mu y \le z \, [P(x, y)]$ |最小の $y \le z$ と $P(x, y)$、または何もない場合は $z + 1$ | |
| $p_n$ | $n$ 番目の素数、$p_0 = 2$ | |
| $\operatorname{ex}(p, x)$ | $x$ の $p$ の指数 | |
| $\operatorname{cons}$、$\operatorname{hd}$、$\operatorname{tl}$ |コードの前に数字を入力し、最初のエントリと残りを入力します。 |
| $\overline{h}(x, y)$ | $h(x, y - 1), \dots, h(x, 0)$の歴史、コード | |
| $A(m, n)$ |アッカーマン・ピーター関数 | @sec:prec-ackermann |
| $[t]$ |用語のコード $t$ | |
| $f_e$ |記号の順序で $1$ の $e$ 番目の項 | |
| $d(e)$ |対角関数 $f_e(e) + 1$ | |
