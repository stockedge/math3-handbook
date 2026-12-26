---
title: チューリングマシンとレジスターマシン
---

第 1 章とこの章では、計算可能な関数の 2 つの定義が示されていますが、それらは異なっています。レジスタ マシンには、任意のサイズの数値を保持するいくつかのセルがあり、チューリング マシンには、固定された有限集合からのシンボルを保持する無制限の多数のセルがあります。このセクションでは、各マシンが他のマシンをシミュレートするため、2 つの定義が同じ部分関数を与えることを示します。それは Minsky のより強力な結果で終わります: 2 つのレジスタで十分です。

## テープに登録します

チューリング マシンは、プログラムのレジスタ $R_0, \dots, R_m$ を単項でブロックごとに保持します。@fig:turm-regm-on-tape のように、各ブロックの後に区切り文字 $\#$ があり、左端にマーカー $\$$ があります。
$$ \$\ 1^{r_0}\ \#\ 1^{r_1}\ \#\ \cdots\ \#\ 1^{r_m}\ \# 。 $$ {#eq:turm-registers}
テープは $\$111\#11\#\#1\#$ for the registers $3、2、0、1$. A register that holds $0$ は空のブロックで、2 つのセパレーターが並んでいます。

::: figure fig:turm-regm-on-tape {fig=f5-turm-regm-on-tape width=1.0}
テープ上の $R_0 = 3$、$R_1 = 2$、$R_2 = 0$、および $R_3 = 1$ をセパレータ間の単項でレジスターします。以下は、$\mathrm{inc}(2)$ の後のテープです。$1$ が $R_2$ のブロックの先頭に挿入され、影が付けられ、その右側のすべてのセルが 1 つ右に移動します。
:::

::: algorithm alg:turm-from-regm (レジスタ プログラムをチューリング マシンにコンパイルする)
1. 入力: $k$ 引数の関数用のプログラム $P = I_1, \dots, I_n$、レジスタ名 $R_0, \dots, R_m$
2. セットアップ: $1^{x_1} \sqcup \cdots \sqcup 1^{x_k}$ では、ブロックの間と最後のブロックの後の各空白に $\#$ を書き込みます。レジスタ $R_{k + 1}, \dots, R_m$ に $\#$ を追加します。戻って、$\#\$ZZQ5QXZR_0$; enter the state of $I_1$ on the cell right of $\$$ と書きます。
3. $\mathrm{inc}(r)$: $r$ 区切り文字を渡します。 $R_r$ のブロックの最初のセルに $1$ を書き込み、テープの残りの部分を 1 セル右にシフトして、状態に 1 つのシンボルを保持します。 $\$$ に戻り、次の命令の状態に入ります。
4. $\mathrm{dec}(r, j)$: $r$ 区切り文字を渡します。 $\#$ ではブロックは空であるため、戻って $I_j$ の状態に入ります。 $1$ で、$X$ とマークし、$\$ZZQ7QXZ\$$ to the mark one cell to the right, which deletes the $1$ に戻り、次の命令の状態に入ります。
5. $\mathrm{halt}$、または $1, \dots, n$ 以外の番号: $R_0$ のブロックを除くすべてのブロックを消去、$\$ZZQ4QXZ1$ of $R_0$ を消去
:::

::: theorem thm:turm-simulates-regm (A Turing machine simulates a register machine) {lean="none: the proof builds a simulation of one machine by another, and it is long"}
すべてのプログラム $P$ およびすべての $k$ について、@alg:turm-from-regm のマシン $M_P$ は、$P$ が計算する $k$ 引数の部分関数 $\varphi^{(k)}_P$ を計算します。したがって、計算可能な部分関数はすべてチューリング計算可能です。
:::

::: proof
テープに @eq:turm-registers のみが保持されている場合は、$P$ の構成 $(\ell; r_0, \dots, r_m)$ と *ステップ* で $M_P$ の構成を呼び出します。その状態は、$I_\ell$ を開始する状態である必要があり、先頭が $\$ZZQ6QXZM_P$ is in step with the start $(1; 0, x_1, \dots, x_k, 0, \dots, 0)$ of the run of $P$ のセルの右側にあります。

$M_P$ が $c$ と歩調を合わせており、$c$ が停止していないとします。 $I_\ell = \mathrm{inc}(r)$ の場合、セパレータをカウントするステートは $R_r$ のブロックの最初のセルで停止します。シフトによりそこに $1$ が書き込まれ、以降のすべてのシンボルが 1 セル分右に移動するため、$R_r$ のブロックは $1$ を獲得し、他のブロックはその長さを維持します。ウォークバックは $\$ZZQ9QXZI_{\ell + 1}$: it is in step with the next configuration $c'$. If $I_\ell = \mathrm{dec}(r, j)$ and $r_r = 0$, the machine finds $\#$ where the block of $R_r$ starts, and enters the state of $I_j$ with the tape unchanged. If $r_r > で止まります。 0$, it marks a $1$ of the block, and the shift moves $\$$ and every cell up to the mark one cell to the right. The marked cell receives the symbol on its left, and the block loses one $1$. Each case takes finitely many steps, so by induction $M_P$ passes through configurations in step with $c_0、c_1、c_2、\dots$。

$P$ の実行が $R_0$ の $r_0$ で停止すると、$M_P$ はクLeanアップに達し、先頭の下の $1^{r_0}$ と他のすべてのセルが空白になった状態で停止します。 $P$ の実行が無限である場合、$M_P$ の実行も無限です。 @def:turm-computableです。
:::

Go 関数 `FromRegm` は @alg:turm-from-regm を実行します。追加すると、$56$ 状態と $140$ 行を持つマシンが構築されます。これは、$11111$ による $328$ ステップの後、$111 \sqcup 11$ で停止します。テスト `TestFromRegm` は、第 1 章の 12 個のプログラムをコンパイルします。その中には、Mult、Div、Rem、およびペアリング解除の 2 つの部分が含まれます。境界までのすべての入力をチェックします。 12 個のうちの 2 個、Loop と HaltsIfEven には、常に停止しない実行があります。各命令にはテープの長さ程度のステップがかかるため、シミュレーションは遅くなりますが、ここではその速度は問題ではありません。

## 2 つの番号のテープ

逆に、レジスター マシンはチューリング マシンのテープを保持できます。テープのアルファベットに $\Gamma = \{ \gamma_0, \gamma_1, \dots, \gamma_{d - 1} \}$、$\gamma_0 = \sqcup$、$d \ge 2$ と番号を付け、各記号をそのインデックスの数字として読み取ります。テープの先頭部分をカットします。先頭から右に向かって外側に読むセルは、数値 $R$ の基数 $d$ の数字、つまり先頭の下の最下位の桁です。先頭の左側のセルは、外側に読み取ると、$L$ という数値の桁になります。有限数のセルを除いてすべてのセルが空白であるため、$L$ と $R$ は自然数です。

ヘッドは $a = R \bmod d$ という数字を読み取ります。 $b$ という数字を書き込むと、$R$ が $R - a + b$ に変わります。右に移動すると頭の下の数字が左半分に移動し、左に移動すると左半分の最初の数字が頭の下に移動します。
$$ \text{right:}\quad L' = dL + b,\quad R' = \Bigl\lfloor \frac{R - a + b}{d} \Bigr\rfloor ; \qquad \text{left:}\quad L' = \Bigl\lfloor \frac{L}{d} \Bigr\rfloor,\quad R' = d\,(R - a + b) + (L \bmod d) . $$ {#eq:turm-move-numbers}
@fig:turm-tape-as-numbers はベース $3$ で移動権を実行します。

::: figure fig:turm-tape-as-numbers {fig=f5-turm-tape-as-numbers width=1.0}
テープは基本 $3$ の 2 つの数字であり、空白は数字 $0$ です。上では、先頭の左側の $1, 2$ セルは $L = 2 + 1 \cdot 3 = 5$ を示し、先頭から $1, 0, 2$ のセルは $R = 1 + 0 \cdot 3 + 2 \cdot 9 = 19$ を示し、先頭は $19 \bmod 3 = 1$ となります。マシンは $2$ と書き込み、右に移動します。以下、$L' = 3 \cdot 5 + 2 = 17$と$R' = (19 - 1 + 2) \operatorname{div} 3 = 6$。
:::

::: theorem thm:turm-regm-simulates (A register machine simulates a Turing machine) {lean="none: the proof builds a simulation of one machine by another, and it is long"}
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ を計算するすべてのチューリング マシン $M$ に対して、$f$ を計算するレジスタ プログラムがあります。したがって、チューリングの計算可能な部分関数はすべて計算可能です。
:::

::: proof
@prop:rgm-macro がプログラムに変換するマクロ プログラムを作成します。 $L$ と $R$ を 2 つのレジスタに保持し、$M$ の状態をその行の番号に保持します。定数 $d$ による乗算と除算は @prop:rgm-mult と @prop:rgm-div で計算でき、剰余 $x - d \lfloor x / d \rfloor$ も計算できるため、数式 @eq:turm-move-numbers はマクロ プログラムの行になります。

1. *入力。* プログラムは、$x_1, \dots, x_k$ から $R$ を計算します。これは、その桁が $1^{x_1} \sqcup \cdots \sqcup 1^{x_k}$ の桁であり、$1$ が記号 $1$ の桁です。 $x_k$ から $x_1$ までは、$R$ に $d$ を乗算し、$1$、$x_i$ 回を加算し、ブランクについては 2 つのブロック間で $d$ を 1 回乗算します。 $L = 0$を設定します。
2. *ステップ* 各状態 $q$ には、行のブロックがあります。 $a = R \bmod d$ を計算し、$0, 1, \dots, d - 1$ に対する $a$ のテストによって、$(q, a)$ ペアのブロックに進みます。 $\delta(q, a) = (b, D, p)$ の場合、そのブロックは $b$ および $D$ の @eq:turm-move-numbers を計算し、$p$ のブロックに進みます。 $\delta(q, a)$ が未定義の場合、出力に送られます。
3. *出力。* $M$ が先頭から $1^y$ で停止し、1 つおきのセルが空白の場合、$R$ の桁は $y$ の 1、次に 0 になります。プログラムは、$R$ の下の $1$ の桁をカウントし、毎回 $d$ で割って、$R_0$ の $y$ で停止します。

全体で $(t+1)$-st 時間、プログラムが状態のブロックに入る瞬間を考えてみましょう。 $t$ の帰納法により、$L$ と $R$ は、$t$ ステップ後の $M$ のテープの 2 つの半分になり、その状態が $M$ の状態になります。したがって、$R_0$ の $f(x_1, \dots, x_k)$ で $M$ が停止すると、プログラムは正確に停止します。
:::

::: theorem thm:turm-equivalence (Turing machines and register machines agree) {lean="none: the proof needs the two simulations, which this library has not stated yet"}
部分関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は、@def:rgm-computable の意味で計算可能である場合にのみチューリング計算可能です。
:::

::: proof
@thm:turm-simulates-regm は一方の方向を与え、@thm:turm-regm-simulates はもう一方の方向を与えます。
:::

単語の関数についても同様です。 $\Sigma$ 上の単語は @prop:rgm-strings の全単射基数による数値であり、両方のマシンは 2 つの形式の間で変換します。今後、「計算可能」とはどちらかを意味し、ボリュームは引数を短くするマシンを使用します。

## レジスタは2つあれば十分

@thm:turm-regm-simulates のプログラムは、入力に関係なく、固定数のレジスタを使用します。 Minsky は、入力と出力が [@minsky1961] でコーディングされている場合、2 つで十分であることを示しました。

::: proposition prop:turm-two-counters (Two registers suffice) {lean="none: the proof codes the registers in one number and simulates the machine, and it is long"}
計算可能な部分関数 $f \colon \mathbb{N} \rightharpoonup \mathbb{N}$ ごとに、次の特性を持つプログラムが存在します。 $R_0$、$R_1$、および増加することのないgoto用のレジスタ$z$のみを指定し、入力$2^x$での実行は、$f(x) \downarrow$の時点で停止し、次に$R_0$の$2^{f(x)}$で停止します。
:::

証拠をスケッチします。 $P$ がレジスタ $R_0, \dots, R_m$ を使用して $f$ を計算し、$p_0 = 2$、$p_1 = 3$、$p_2 = 5$、... を素数とします。 2 つのレジスタ プログラムは、一方のレジスタに $N = p_0^{r_0} p_1^{r_1} \cdots p_m^{r_m}$ という数値を保持し、もう一方のレジスタをスクラッチとして使用します。 $\mathrm{inc}(i)$ は、$N$ に $p_i$ を乗算します。つまり、$N$ をスクラッチ レジスタに移動し、削除するユニットごとに $p_i$ を加算します。 $\mathrm{dec}(i, j)$ は、$p_i$ が $N$ を除算するかどうかをテストします。$p_i$ で除算するときに $N$ をスクラッチ レジスタに移動し、剰余を現在のラインに保持します。これには、$p_i$ ラインのみが必要です。余りが $0$ の場合、商は $N / p_i$ です。それ以外の場合は、乗算して剰余を加算し、ジャンプします。プログラムは、最初に $2^x$ を $3^x$、つまり $r_1 = x$ のコードに変換し、最後に最後のレジスタのコードを $2^{r_0}$ に変換します。 @exr:turm-minsky が詳細を尋ねます。コーディングが重要です。$x$ から始まる 2 つのレジスタを持つプログラム自体ははるかに弱いです。このボリュームでは 2 レジスタ形式は再度使用されていませんが、マシンに必要な量がいかに少ないかを示しています。

::: check chk:turm-equivalence
1. レジスタ $R_0 = 0$、$R_1 = 2$、$R_2 = 1$ にテープ @eq:turm-registers を書き込みます。 $\mathrm{dec}(1, j)$ の次は何ですか?
2. ベース $3$ では、@fig:turm-tape-as-numbers と同様に $L = 5$ および $R = 19$ を使用すると、マシンは $0$ を書き込み、左に移動します。 $L'$と$R'$を@eq:turm-move-numbersで計算し、テープ上で確認します。
3. 2 つのレジスタ プログラムがレジスタ $r_0 = 1$、$r_1 = 0$、$r_2 = 2$ に対して保持するコード $N$ はどれですか? $\mathrm{inc}(1)$の後の$N$とは何ですか?
:::
