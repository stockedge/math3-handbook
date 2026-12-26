---
title: 演習
---

::: exercise exr:cum-list-stages {level=1}
$V_2$ と $V_3$ のメンバーをリストし、それぞれのアッカーマン コードを示します。 $V_3$ のメンバーを木として描きます。
:::

::: exercise exr:cum-small-ranks {level=1}
各セットのランクを求めます。

1. $\{\{\{\emptyset\}\}\}$。
2. $\{\emptyset, \{\emptyset, \{\emptyset\}\}\}$。
3. $\{5, \{3\}\}$、$3$ と $5$ はノイマン数です。
4. $\{\omega\}$と$\omega + 1$。
5. $\omega \times \omega$。
:::

::: exercise exr:cum-v4-size {level=1}
$V_4$ には何人のメンバーがいますか?そのうちの何人が正確に $3$ のランクを持っていますか? $V_5$ のメンバーのうち、ちょうど 2 人のメンバーがいるメンバーは何人いますか?
:::

::: exercise exr:cum-stage-transitive {level=2}
$\mathcal{P}(x)$ が推移的である場合に、集合 $x$ が推移的であることを証明します。これを使用して、@prop:cum-stage-transitive のパート 1 の 2 番目の証明を行います。
:::

::: exercise exr:cum-rank-powerset {level=2}
$\operatorname{rank}(\mathcal{P}(x)) = \operatorname{rank}(x) + 1$、$\operatorname{rank}(\bigcup x) \le \operatorname{rank}(x)$、$\operatorname{rank}(\{x\}) = \operatorname{rank}(x) + 1$ を証明してください。 $x$と$\operatorname{rank}(\bigcup x) = \operatorname{rank}(x)$をセットで贈ります。
:::

::: exercise exr:cum-subset-rank {level=2}
$\operatorname{rank}(x) \le \alpha$ のときに $x \subseteq V_\alpha$ であることを証明してください。 $x \subseteq y$ は $\operatorname{rank}(x) \le \operatorname{rank}(y)$ を意味し、$\operatorname{rank}(V_\alpha) = \alpha$ を意味すると推測します。
:::

::: exercise exr:cum-v-omega-countable {level=2}
選択公理を使用せずに、$V_\omega$ が可算であることを証明します。次に、各順序数 $\alpha$ に対して $|V_{\omega + \alpha}| = \beth_\alpha$ であることを証明します。どの段階で選択が必要ですか?
:::

::: exercise exr:cum-compute-sizes {level=2 compute=true}
@alg:cum-stage を使用して、$n \le 5$ の $|V_n|$ を計算します。 $n \le 5$ ごとに、各ランクの $V_n$ のメンバーをカウントし、$|V_{r+1}| - |V_r|$ と比較します。
:::

::: exercise exr:cum-compute-rank {level=2 compute=true}
@alg:cum-rank を使用して、コード $0$ から $20$ のセット、およびコード $1000$、$65535$、および $2^{40}$ のランクを計算します。 $c$ のどのコードで、$\operatorname{rank}(c)$ が $c$ のビット長と等しいですか?
:::

::: exercise exr:cum-compute-closure {level=2 compute=true}
@alg:cum-transitive-closure を使用して、コード $x = 4, 16, 100, 1000$ の $\operatorname{TC}(x)$ を計算します。 $64$ 以下のコードは推移的ですか?ノイマン数 $0, 1, 2, 3, 4$ のコードと比較してください。
:::

::: exercise exr:cum-foundation-converse {level=3}
基礎の公理を使わずに ZF で作業し、$\mathrm{WF} = \bigcup_\alpha V_\alpha$ にします。各セットが $\mathrm{WF}$ の場合に基礎が正確に保持されることを証明します。一方向は @thm:cum-foundation-hierarchy です。もう 1 つは、$\mathrm{WF}$ の空でないメンバーの各セットに最低ランクのメンバーがあることを示します。
:::

::: exercise exr:cum-omega-one {level=3}
$V_{\omega_1}$ が代替品ではないことを証明します。適切に順序付けする $\omega$ のリレーションを使用します。それぞれは $V_{\omega + 2}$ のメンバーであり、その順序タイプは可算順序数です。
:::

::: exercise exr:cum-inaccessible-model {level=3}
$\kappa$ にアクセスできないようにします。

1. $V_\kappa$のべき乗集合公理と置換スキーマの証明を書き出して、$\kappa$の各プロパティがどこで使われているかを言いなさい。
2. $\kappa$ を不可算基数とし、$V_\kappa$ を ZFC のモデルとします。 $\kappa$ が強力な制限であることを証明します。
:::

::: exercise exr:cum-reflection-one {level=3}
$\psi(x, y)$ を量化子がすべて有界である数式とし、$\varphi(x) = \exists y\, \psi(x, y)$ とします。 $\varphi$ のみに対して @thm:cum-reflection を、最後の引数を使用して、式の帰納法を使用せずに証明します。次に、$\varphi$ の終了プロパティを持つ極限順順序数 $\alpha$ が閉じたクラスを形成することを示します。そのような順順序数の極限にもそのプロパティがあります。
:::

::: exercise exr:cum-zermelo-paper {level=4 source=zermelo1930}
1930 年の Zermelo の論文は、セットではないオブジェクトである ureelements のセットに基づいて累積的な階層を構築し、そのタイトル名は「境界番号」(Grenzzahlen) です。論文を読んで、その境界番号が @def:cum-inaccessible のアクセスできない基数と @thm:cum-inaccessible-model にどのように関係しているかを説明してください。
:::

::: exercise exr:cum-levy-paper {level=4 source=levy1960}
1960 年のレヴィの論文では、反射原理と強い無限の公理スキーマが研究されています。その原則の 1 つを述べ、それを @thm:cum-reflection と比較してください。2 つのうちのどちらが ZF の定理で、どちらが新しい公理ですか?
:::
