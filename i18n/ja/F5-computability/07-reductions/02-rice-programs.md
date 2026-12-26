---
title: プログラムに関する質問
---

コンパイラは、プログラムが入力ごとに停止するかどうか、または 2 つのプログラムが同じ関数を計算するかどうかのテストから利益を得ます。このセクションでは、どちらのテストも存在しないことを示しています。どちらの証明も 1 つのプログラムファミリーを使用します。

$P_c$ を、$(e, y)$ で $\Phi(e, e)$ を実行し、$0$ を出力する 2 つの入力のプログラムとします。 $g(e) = s^1_1(c, e)$にしましょう。次に、$y$ 上の $P_{g(e)}$ は、$e$ 上で $P_e$ を実行し、返される内容を無視して、$0$ を出力します。それで
$$ \varphi_{g(e)}(y) \simeq \begin{cases} 0 & \text{if } e \in K, \\ \text{undefined} & \text{if } e \notin K, \end{cases} $$ {#eq:ライス-g}
$y$ごとに。関数 $g$ は、基本的な帰納的および単射的です (@thm:halt-smn、@exr:halt-smn-length)。 $P_e$ が 1 つの入力で停止するかどうかという質問は、$P_{g(e)}$ がすべての入力で停止するか、それとも任意の入力で停止するかという質問に変わります。

::: proposition prop:rice-totality (全体性は判断不能)
$\mathrm{Tot} = \{ e : \varphi_e \text{ is total} \}$のセットは$K \le_1 \mathrm{Tot}$を満たします。したがって、$\mathrm{Tot}$ は決定できません。
:::

::: proof
@eq:rice-g とは、$e \in K$ の場合、$\varphi_{g(e)}$ は合計であり、$e \notin K$ の場合、どこにも定義されていません。つまり、$e \in K \iff g(e) \in \mathrm{Tot}$、$g$ は 1 対 1 の削減になります。 @prop:rice-down と @thm:halt-halting が証明を終了します。
:::

::: lean prop:rice-totality
:::

これは @exr:halt-total-set の答えです。第 8 章では、$\mathrm{Tot}$ が $K$ よりも難しいことを示しています。$\mathrm{Tot}$ から $K$ までは減少しません。

::: proposition prop:rice-equivalence (同等かどうかは判断できない)
1 つの引数の同じ関数を計算するプログラムのペアの集合 $\mathrm{Eq} = \{ \pi(a, b) : \varphi_a = \varphi_b \}$ は、$K \le_1 \mathrm{Eq}$ を満たします。したがって、$\mathrm{Eq}$ は決定できません。
:::

::: proof
空のプログラム $P_0$ は $R_0 = 0$ と同時に停止するため、$\varphi_0$ は定数 $0$ になります。 @eq:rice-g、$\varphi_{g(e)} = \varphi_0$、正確には $e \in K$ のとき。したがって、$e \mapsto \pi(g(e), 0)$ は $K$ を $\mathrm{Eq}$ に縮約しますが、$g$ と $\pi$ がそうなので、これは単射的です。
:::

::: lean prop:rice-equivalence
:::

この証明のプログラム $P_0$ は簡単なので、「このプログラムは定数 $0$ を計算しますか?」というテストさえも問題ありません。存在できない。等価性テストでは、$0$ に固定された 1 つの引数で答えられます。

同じ $g$ でさらに多くの疑問が解決されます。 @eq:rice-g、$e \in K$ とは、$P_{g(e)}$ が $0$ で停止したとき、まさに $W_{g(e)}$ が空でないとき、および $\varphi_{g(e)}$ が定数 $0$ のときです。したがって、$g$ は、$K$ から各セットへの 1 対 1 の削減です。
$$ \{ e : \varphi_e(0) \downarrow \}, \qquad \{ e : W_e \neq \emptyset \}, \qquad \{ e : \varphi_e = \varphi_0 \} $$
そしてそれらはどれも決定可能ではありません。 1つ目は@exr:halt-zero-inputです。入力なしで停止するプログラムのセット $E = \{ e : W_e = \emptyset \}$ の場合、$g$ は $e \in K \iff g(e) \notin E$ を与えるため、$K \le_1 \mathbb{N} \setminus E$ と $E$ も決定できません。

各証明は同じ形式を持っていました。つまり、$e$ で $P_e$ を待機し、その後、質問されたプロパティが異なる 2 つの方法のいずれかで動作するプログラムです。次のセクションでは、パターンを 1 つの定理にします。

::: check chk:rice-programs
1. $g$ を使用して、$K$ の 1 対 1 のリダクションを $\{ e : \varphi_e(7) = 0 \}$ に書き込みます。
2. セット $\{ e : P_e \text{ has at most } 10 \text{ instructions} \}$ は決定可能ですか?
3. @prop:rice-equivalence の証明は、$\{ \pi(a, b) : W_a = W_b \}$ が決定不可能であることも示していますか?
:::
