---
title: 演習
---

::: exercise exr:prec-pred {level=1}
1. $\operatorname{pred}$ が初期関数のみの構成ではないことを示します。 (そのような構成については、@sec:prec-initial の意見を参考にしてください。)
2. 再帰を展開して $3$ で項 $\operatorname{pred} = \operatorname{Rec}(0, \operatorname{proj}^2_1)$ を評価し、@alg:prec-eval の意味で呼び出しをカウントします。
:::

::: exercise exr:prec-ackermann-hand {level=1}
@eq:prec-ackermann から $A(1, 3)$ と $A(2, 2)$ を計算し、それぞれの方程式を使用します。 $A(1, n) = n + 2$ および $A(2, n) = 2n + 3$ と比較して結果を確認します。
:::

::: exercise exr:prec-loop-monus {level=1}
深さ $1$ の $\operatorname{sg}(x)$ と、深さ $2$ の $x \mathbin{\dot -} y$ の LOOP プログラムを作成します。 2 つ目は $5, 2$ と $2, 5$ で実行します。
:::

::: exercise exr:prec-divides {level=2}
述語 $x \mid y$、「$x$ は $y$ を除算する」が原始帰納的であることを、有界存在量化子を使用する場合と $\operatorname{rem}$ を使用する場合の 2 つの方法で示します。 $x = 0$、$y = 0$ のときは $0 \mid y$ に注意し、そこで 2 つの方法が一致することを確認します。
:::

::: exercise exr:prec-prime-bound {level=2}
1. $p_{n + 1} \le p_0 p_1 \cdots p_n + 1$ を証明し、$p_n \le 2^{2^n}$ と結論付けます。
2. パート 1 を使用して、@prop:prec-nth-prime の再帰を行わずに、単一の有界最小化によって $p_n$ を定義します。 (ヒント: $p_n$ は、その下にちょうど $n$ の素数がある素数です。)
:::

::: exercise exr:prec-row-three {level=2}
すべての $n$ について $A(3, n) = 2^{n + 3} - 3$ であることを証明します。
:::

::: exercise exr:prec-ackermann-rows {level=2}
$2 \uparrow\uparrow k$ を $k$ の 2 つ、$2 \uparrow\uparrow 1 = 2$ と $2 \uparrow\uparrow (k + 1) = 2^{2 \uparrow\uparrow k}$ の塔とします。

1. $A(4, n) = 2 \uparrow\uparrow (n + 3) - 3$ を証明してください。
2. $A(4, 2)$ は 10 進数で何桁ですか?
:::

::: exercise exr:prec-fibonacci {level=2}
値のコース再帰によってフィボナッチ数を定義します。@eq:prec-course-of-values のステップ $g$ を与え、リストとして $\overline{F}(4)$ を計算します。 @sec:prec-course-of-values のペア $a, b$ と比較してください。2 つの定義のどちらが、あるステップから次のステップへとより多くの情報を伝えますか?
:::

::: exercise exr:prec-rows-pr {level=2}
1. @eq:prec-ackermann-iterate を使用した $m$ の帰納法により、各固定 $m$ に対して行 $n \mapsto A(m, n)$ が原始帰納的であることを証明します。
2. 証明により、各行に項 $t_m$ が与えられます。これでは、$A$ がプリミティブ帰納的であることが示されないのはなぜですか?
:::

::: exercise exr:prec-ackermann-steps {level=2}
$N(m, n)$ を、@sec:prec-ackermann の再帰による @alg:prec-ackermann のステップ数とします。 $N(1, n) = 2n + 2$ と $N(2, n) = 2n^2 + 7n + 5$ を証明し、2 番目をそこにある表と照合します。
:::

::: exercise exr:prec-diagonal-max {level=2}
$f_0, f_1, \dots$ を @thm:prec-diagonal と $D(x) = \max_{e \le x} f_e(x) + 1$ のリストとします。

1. $D$ が合計で計算可能であること、およびすべての単項プリミティブ再帰 $f$ に対して、すべての $x \ge e$ に対して $D(x) > f(x)$ を持つ $e$ が存在することを示します。
2. $D$ はプリミティブ帰納的ではないと結論付けます。この章の 2 つの証明のうち、成長による証明と対角線による証明のどちらにこの議論は似ていますか?
:::

::: exercise exr:prec-loop-depth-one {level=3}
最大 $1$ の深さのすべての LOOP プログラム $P$ に対して、$P$ が計算する関数 $f$ がすべての $x$ について $f(x) \le c\,(\max x + 1)$ を満たすような定数 $c$ が存在することを証明します。 (実行中、すべてのレジスターがそのような境界の下に留まることを示します。) $1$ の深さのプログラムは $x \cdot y$ を計算しないと結論付けます。
:::

::: exercise exr:prec-loop-while {level=3}
1. LOOP プログラムに命令 $R_i \leftarrow R_i \mathbin{\dot -} 1$ および $\mathrm{IF}\ R_i = 0\ \mathrm{THEN}\ Q\ \mathrm{END}$ を追加します。新しい命令を LOOP プログラムに変換することで、新しいプログラムがそれ以上関数を計算しないことを示します。
2. 代わりに、命令 $\mathrm{WHILE}\ R_i \ne 0\ \mathrm{DO}\ Q\ \mathrm{END}$ を追加します。これは、$Q$ を $R_i \ne 0$ の間実行し、各パスの前に $R_i$ を再度読み取ります。 WHILE を持つプログラムは $A$ を計算し、WHILE を持つプログラムは停止しないことを示します。
:::

::: exercise exr:prec-ackermann-graph {level=3}
$A$ の *グラフ* は、$m, n, v$ の述語 $A(m, n) = v$ です。 $A$ はそうではありませんが、それが原始帰納的であることを証明します。

1. @alg:prec-ackermann のスタック $a_1, \dots, a_j, b$ の場合、先頭に $b$ があり、その *値* を $A(a_1, A(a_2, \dots A(a_j, b) \dots))$ にします。ステップによって値が変更されないこと、および値が少なくとも $b + j$ であることを示します。
2. $A(m, n) = v$ を使用した $m, n$ での実行では、各スタックには最大でも $v + 1$ の番号があり、それぞれの番号は最大でも $\max(m, v)$ であり、実行には最大で $K(m, v) = (v + 1)^2 (m + 1)^{v}$ のステップが必要であると結論付けます。
3. コード化されたスタック上で @alg:prec-ackermann の $t$ ステップを実行する関数が原始帰納的であることを示し、証明を終了します。
4. これでは、$v$ の限定検索で $A(m, n)$ を計算できないのはなぜですか?
:::

::: exercise exr:prec-ackermann1928 {level=4 source=ackermann1928}
アッカーマンの論文 [@ackermann1928] を読んでください。彼の関数 $\varphi(a, b, n)$ には 3 つの引数 $\varphi(a, b, 0) = a + b$ があり、各レベル $n + 1$ はレベル $n$ を反復します。

1. 方程式を書き、レベル $n = 1$ と $n = 2$ が $a \cdot b$ と $a^b$ であることを確認します。 $n = 3$のレベルは何ですか?
2. この章の再帰では $\varphi$ を定義できないことを彼が証明している場所を見つけて、彼の証明の計画を @thm:prec-ackermann-dominates の計画と比較してください。
:::

::: exercise exr:prec-peter1935 {level=4 source=peter1935}
ピーターの論文 [@peter1935] とロビンソンの論文 [@robinson1948] を読んでください。

1. Péter の 2 つの引数の関数は、正確には @def:prec-ackermann の $A$ ではありません。ロビンソンはどのような単純化を行いましたか?
2. ペーターはまた、成長による議論のほかに、対角線上の議論によってクラスを去りました。彼女の対角線の議論を @thm:prec-diagonal と比較してください。
:::

::: exercise exr:prec-compute {level=2 compute=true}
Go パッケージ `examples/F5/prec` を `examples` の `go test ./F5/prec` とともに使用するか、独自のプログラムを使用します。

1. $m \le 3$ および $n \le 6$ の場合、`AckStack` が $N(m, n)$ ステップで $A(m, n)$ を返すこと、および $m \ge 1$ の場合、最上位のスタックに $A(m, n)$ の数値が保持されていることを確認します。 $m = 0$の高さはどれくらいですか？
2. `AckStack(4, 1, nil)` を実行して時間を計測します。ステップがスタック上の最大の数値を最大 $1$ 上げることを示し、$4, 2$ での実行には少なくとも $2^{65\,536} - 7$ ステップかかると結論付けます。
3. `Eval` で $\operatorname{mult}(3, 4)$ と $4!$ を評価し、@sec:prec-recursion のカウント $2 + y(3x + 5)$ と $178$ を確認します。
:::

::: exercise exr:prec-lean {level=2 lean=true}
Mathlib は、最初の行の補題 `ack_one`、`ack_two`、および `ack_three` を使用して Ackermann-Péter 関数を `ack` として定義し、単項関数の @thm:prec-ackermann-dominates の形式である `exists_lt_ack_of_nat_primrec` を証明します。 `ack_three` から Leanで `ack 3 2 = 29` を証明します。 `exists_lt_ack_of_nat_primrec` のステートメントを読んで、@thm:prec-ackermann-dominates と比較してください。
:::

::: lean exr:prec-lean
:::
