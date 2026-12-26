---
title: 歩数を数える
---

実行時間はステップ数 (@def:turm-configuration) であり、入力の長さの関数として測定されます。

::: definition def:pnp-time (時間)
1. $M$ を、入力アルファベット $\Sigma$ 上のすべての単語で停止する 1 つまたは複数のテープ (@def:turm-machine、@def:turm-multitape) を備えたチューリング マシンとします。 $w$ 上の $M$ の時間 $t_M(w)$ は、$w$ 上で実行したステップ数です。 $M$ の **時間計算量** は次の関数です
$$ t_M(n) = \max \{ t_M(w) : w \in \Sigma^*, \ |w| = n \} . $$
2. 算術演算を伴うレジスタ プログラムには、@def:rgm-program とさらに 4 つの命令があります。$\mathrm{add}(i, j, k)$ は、$R_i$ を $R_j + R_k$ に、$\mathrm{sub}(i, j, k)$ を $R_j \mathbin{\dot -} R_k$ に、$\mathrm{half}(i, j)$ を $\lfloor R_j / 2 \rfloor$ に、$\mathrm{mul}(i, j, k)$ を $R_j R_k$ に設定します。実行の *単位コスト* は、$\mathrm{halt}$ を除く、実行される命令の数です。その*対数コスト*は、そのような各命令 $1$ に各レジスタ引数のバイナリ長 $\ell(R)$ を加えたもので、繰り返しと命令の前でカウントされます ($x \ge 1$ の場合は $\ell(0) = 0$ と $\ell(x) = \lfloor \log_2 x \rfloor + 1$)。
:::

::: lean def:pnp-time
:::

時間の複雑さは最悪のケースです。 @prop:turm-binary-successor の成功は、$1$ を 2 進数の数値に加算します。 $1^n$ 以外の長さ $n$ の各ワードで $2n + 2$ ステップがかかり、$1^n$ では $2n + 3$ ステップがかかり、$n = 0$ の場合も $t_{\mathrm{Succ}}(n) = 2n + 3$ になります。 @prop:turm-palindromes のマシン Pal は、長さ $n$ の各回文で $(n + 1)(n + 2)/2 + 1$ ステップを実行し、言い換えるとそれより少ないステップを実行するため、これは $t_{\mathrm{Pal}}(n)$ になります。 `TestWorst` は、$n \le 10$ の両方をチェックします。

数値 $x$ は、単項では $x$、二進では $\ell(x)$ の長さを持ちます。そのため、@sec:rgm-computable の乗算プログラムの $7xy$ ステップは、二進では指数関数になります。これからは数字は2進数になります。

::: algorithm alg:pnp-steps (歩数を数える)
入力: チューリング マシン $M$ および長さ $n$。

1. $\{ 0, 1 \}$ から $n$ までの長さの各単語 $w$: $w$ で $M$ を実行し、そのステップをカウントします。
2. 最大のカウント ($t_M(n)$) を返します。
:::

@fig:pnp-steps は、$0^n$、$n \le 64$ 上の回文用に 3 台のマシンをプロットします。 Pal には 1 つのテープがあり、@sec:turm-variants の Pal2 には 2 つのテープがあり、$3n + 4$ ステップを実行し、3 つ目は 1 つのテープ (@thm:turm-multitape) で Pal2 をシミュレートします。

::: figure fig:pnp-steps {fig=f5-pnp-steps width=1.0}
対数軸上の $0^n$、$n = 1, 2, 4, \dots, 64$ 上の回文の 3 台のマシンのステップ (破線 $n$ および $n^2$)。 2 本のテープを備えた Pal2 は、$1$ の傾斜線に従います。 Pal と Pal2 の 1 テープ シミュレーションは、$2$ の傾斜線に従います。
:::

::: check chk:pnp-time
1. $t_{\mathrm{Pal}}(4)$ とは何ですか? $4$ のどの長さの単語がそれに達しますか?
2. マシンは $x$ の 2 進数で $x + 1$ ステップを実行します。入力の長さ $n$ の関数としての時間計算量はどれくらいですか?
3. $R_1 = 12$のときの$\mathrm{mul}(1, 1, 1)$の対数コストはいくらですか?
:::
