---
title: 対角化できないこと
---

対角線引数は、決定可能なセットを c.e. から分離しました。を設定し、$\mathrm{BH}_2$ から P を分離しますが、P を NP から分離することはできません。

*オラクル マシン* は、2 番目のテープ、クエリ テープ、およびさらに 3 つの状態 $q_?$、$q_{\mathrm{yes}}$、$q_{\mathrm{no}}$ を持つチューリング マシンです。実行にはオラクル $A \subseteq \{ 0, 1 \}^*$ があります。マシンは、$q_?$ から、クエリ テープ上の単語が $A$ にある場合は $q_{\mathrm{yes}}$ に、そうでない場合は $q_{\mathrm{no}}$ に 1 ステップで進みます。これは、$\mathrm{ask}$ の代わりにクエリ テープを備えた @def:ahier-oracle のオラクル マシンです。 $\mathrm{P}^A$ および $\mathrm{NP}^A$ は、Oracle $A$ を備えた Oracle マシンの P および NP です。

::: theorem thm:pnp-baker-gill-solovay (Baker, Gill and Solovay, stated) {lean="none: the book states this result without a proof"}
$A$ および $B$ と $\mathrm{P}^A = \mathrm{NP}^A$ および $\mathrm{P}^B \ne \mathrm{NP}^B$ [@baker1975] のセットがあります。
:::

オラクル (@fig:pnp-oracles) をスケッチします。 $A$ の場合は、$\mathrm{BH}_2$ を使用します。セットを決定するマシンは、$1$ に応答する代わりに停止し、$0$ に応答する代わりにループすることができます。 $\mathrm{bin}(2^{n^k})$ には $n^k + 1$ 桁があるため、1 つのクエリで $2^{n^k}$ ステップの実行が解決されるため、$\mathrm{P}^A$ には $2^{n^k}$ で決定されたすべてのセットが含まれます。オラクル $A$ を使用する検証者は多項式的に多くのクエリを作成し、それぞれのクエリに指数関数的な時間で応答し、すべての証明書を試すと指数関数的に時間がかかります。ということで$\mathrm{NP}^A \subseteq \mathrm{P}^A$。

$B$ の場合は、1 つのクエリで $\mathrm{NP}^B$ にある $L_B = \{ 1^n : B \text{ has a word of length } n \}$ とします。 $B$ は、クロック $n^i$ を備えたオラクル マシン $M_i$ に対して段階的に構築されます。段階 $i$ では、$n^i < 2^n$ を使用して、これまでにクエリされたすべての単語より大きい $n$ を選択し、$1^n$ で $M_i$ を実行します。 $1$ と応答した場合は、$B$ に $n$ という長さの単語を入れません。 $0$ と応答した場合は、クエリしていない長さ $n$ の単語を入力します。いずれにしても、$M_i$ は $1^n$ では間違っているため、$L_B \notin \mathrm{P}^B$ (@exr:pnp-baker1975) になります。

::: figure fig:pnp-oracles {fig=f5-pnp-oracles width=1.0}
@thm:pnp-baker-gill-solovay の 2 つのオラクルを備えた 1 つのオラクル マシン。 $A = \mathrm{BH}_2$ の場合、1 つのクエリで指数関数的な実行が解決され、$\mathrm{P}^A = \mathrm{NP}^A$ になります。 $B$ では、$1^n \in L_B$ の証人が $2^n$ 単語と $\mathrm{P}^B \ne \mathrm{NP}^B$ の間に隠れます。
:::

証明は、その中のすべてのマシンが同じオラクルを取得したときに正しいままであるかどうかを*相対化*します。ユニバーサルマシンがクエリを渡すため、シミュレーションと対角化は相対化されます。 $\mathrm{P} \ne \mathrm{NP}$ の相対証明は $\mathrm{P}^A \ne \mathrm{NP}^A$ を証明し、$\mathrm{P} = \mathrm{NP}$ の 1 つは $\mathrm{P}^B = \mathrm{NP}^B$ を証明します。したがって、シミュレーションと対角化では P と NP を解決できません。

::: check chk:pnp-relativize
1. $\mathrm{P}^{\mathrm{BH}_2}$ には $\mathrm{BH}_2$ が含まれているのに、P には含まれていないのはなぜですか?
2. $B$ の構築において、なぜ $n$ が前の段階でクエリされたすべての単語よりも大きくなければならないのでしょうか?
:::
