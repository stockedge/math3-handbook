---
title: 複雑さは計算可能ではありません
---

ベリーのパラドックスは、「19 音節未満で名前を付けることができない最小の整数」を要求します。このフレーズには 18 音節があるため、整数の名前は 19 未満になります。ラッセルは 1908 年にこのパラドックスを印刷し、オックスフォード [@russell1908] のボドリアン図書館の G. G. ベリーの著作であるとクレジットしました。 「名前を付けることができる」ということは証明するには曖昧すぎますが、「$\ell$ の長さのプログラムによって出力される」ということはそうではなく、この逆説は定理になります。

::: theorem thm:kolm-uncomputable ($C$ is not computable) {lean="none: the proof needs a machine that searches for strings of high complexity, and it is long"}
$g$ を、文字列から $\mathbb{N}$ とすべての $x$ に対する $g(x) \le C(x)$ までの合計の計算可能な関数とします。次に、$g$ は制限されます。特に、$C$ は計算できません。
:::

::: proof
$g$ が無制限であると仮定します。 $B$ を、$p$ で $L = \mathrm{num}(p)$ を設定し、文字列 $x$ を順番に実行し、最初の $x$ を $g(x) > L$ で出力するマシンとします。 $g$ は合計であり、制限がないため、$B$ は合計です。 $x_L = B(\mathrm{str}(L))$にしましょう。それから
$$ L < g(x_L) \le C(x_L) \le C_B(x_L) + c_B \le |\mathrm{str}(L)| + c_B \le \log_2(L + 1) + c_B $$
by @thm:kolm-invariance。これは $L \ge \log_2(L + 1) + c_B$ で一度失敗しますが、これはすべての大きな $L$ に当てはまります。したがって、$g$ は有界です。 $C$ 自体は @thm:kolm-incompressible によって制限されていないため、計算できません。
:::

マシン $B$ は矛盾しています。マシンは $L$ を超える複雑さの文字列を出力しますが、そのプログラムには約 $\log_2 L$ ビットがあります。 @fig:kolm-berry は、不等式の両側をプロットします。

::: figure fig:kolm-berry {fig=f5-kolm-berry width=0.9}
左: $B$のコードとバイナリの数字$L$から作られた$g(x) > L$で最初の文字列$x$を検索するプログラム。右: $c_B$ の 1 つの値の線 $L$ と曲線 $\log_2(L + 1) + c_B$。待ち合わせ場所 $L_B$ を超えると、見つかった文字列は $C(x) > L$ と $L$ より短い説明になります。
:::

したがって、増大する $C$ の下限を計算するプログラムはありません。上限は別の問題です。すべての短いプログラムで $U$ を一度に実行します。出力 $x$ で停止すると、その長さは $C(x)$ の上限になります。

::: proposition prop:kolm-from-above ($C$ is computable from above) {lean="none: the proof is long and is left to a later pass"}
$c$ を @prop:kolm-upper の定数とし、$C_s(x)$ を $p$ を超える最小の $|p|$ とし、$|p| \le |x| + c$ で $U$ が $s$ ステップ内の出力 $x$ で停止するか、存在しない場合は $|x| + c$ とします。すると、$s$、$x$では$C_s(x)$が計算可能ですが、$s$、$C(x) = \lim_{s \to \infty} C_s(x)$では増えません。したがって、次のようになります。

1. $C$ は、$\mathrm{num}(x)$ (@def:ahier-limit-computable) の関数として計算可能な制限です。
2. セット $\{ (x, L) : C(x) \le L \}$ は、ペアリング関数 (@alg:rgm-pair) を介した $(\mathrm{num}(x), L)$ のペアのセットとして表され、文字列 $x$ と $C(x) < |x|$ のセットも同様です。
:::

::: proof
$|p| \le |x| + c$ を含む $p$ の数は有限であり、$s$ ステップに対する $U$ の実行が計算になります。ステップが増えると停止するプログラムが増えるため、$C_s(x)$ は増加しません。 $x$ の最も短い記述の長さは最大 $|x| + c$ で、その実行はあるステップ数 $s_0$ 内で停止するため、$s \ge s_0$ の場合は $C_s(x) = C(x)$ になります。パート 2 では、$C(x) \le L$ は、@thm:cenum-equivalent-forms のフォーム 4 である $s$ の $C_s(x) \le L$ と正確に一致します。 $x \ne \varepsilon$ と $C(x) < |x|$ の文字列は、このセットの $(x, |x| - 1)$ の文字列であり、$\varepsilon$ はその中にはありません。
:::

各推測 $C_s(x)$ は下に移動することしかできませんが、それがいつ限界に達するかはプログラムにはわかりません。 @exr:kolm-immune により、文字列 $x$ と $C(x) < |x|$ は自然な単純セット (@def:tdeg-simple) を形成します。

::: check chk:kolm-uncomputable
1. @thm:kolm-uncomputable の証明で、$g$ が合計であることはどこで使用されますか?
2. $x \mapsto \min(C(x), 5)$ は計算可能ですか?あなたの答えは @thm:kolm-uncomputable と矛盾しますか?
3. $\{ x : C(x) \ge |x| \}$ は決定可能ですか?シーですか？
:::
