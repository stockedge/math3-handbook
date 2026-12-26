---
title: モデル内の関係
---

ポセット $\{\mathbb{1}, a, b\}$ と名前 $\tau = \{(\emptyset, a), (\emptyset, b)\}$ を考えてみましょう。各汎用フィルターには $a$ または $b$ が含まれるため、条件 $\mathbb{1}$ では $\emptyset \in \tau$ が強制法されます。しかし、$\tau$ には $(\emptyset, \mathbb{1})$ というエントリはありません。 $M$ の人は、「フィルター」という単語なしで $\mathbb{1}$ がステートメントを強制法していることをどのようにして確認できるのでしょうか?

その人はより強い状況に目を向けます。 $\mathbb{1}$ より下には、重要なエントリーを伴うより強力な条件が常に存在します。条件 $a$ と $b$ は密なセットを形成します。したがって、「各汎用フィルターについて」を「高密度の条件セットについて」に置き換えます。

## 定義

::: definition def:fnam-star (関係性⊩*)
$\mathbb{P}$ を強制法ポーズセットとします。 $p \in \mathbb{P}$、$\mathbb{P}$ 名 $\sigma, \tau, \pi, \bar{\tau}$、および $=$、$\in$、$\neg$、$\wedge$、および $\forall$ で構築された式の場合、リレーション $p \Vdash^* \varphi(\bar{\tau})$ はこれらの句によって定義されます。

1. すべての $\pi \in \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ とすべての $q \le p$ がある場合に限り、$p \Vdash^* \sigma = \tau$: $q \Vdash^* \pi \in \tau$ がある場合に限り、$q \Vdash^* \pi \in \sigma$。
2. 次のプロパティを持つ $q \le p$ のセットが $p$ より下に密である場合に限り、$p \Vdash^* \pi \in \tau$: $q \le r$ および $q \Vdash^* \pi = \sigma$ を持つエントリ $(\sigma, r) \in \tau$ があります。
3. $q \Vdash^* \varphi(\bar{\tau})$ を持つ $q \le p$ がない場合に限り、$p \Vdash^* \neg \varphi(\bar{\tau})$。
4. $p \Vdash^* \varphi(\bar{\tau})$ および $p \Vdash^* \psi(\bar{\tau})$ の場合に限り、$p \Vdash^* \varphi(\bar{\tau}) \wedge \psi(\bar{\tau})$。
5. $\mathbb{P}$ 名 $\tau$ ごとに $p \Vdash^* \varphi(\tau, \bar{\tau})$ の場合に限り、$p \Vdash^* \forall x\, \varphi(x, \bar{\tau})$。

$\mathbb{P} \in M$ については、$M$ の定義を読み取ります。すると、名前は$M^{\mathbb{P}}$のものになります。
:::

$\varphi \vee \psi$ は $\neg(\neg \varphi \wedge \neg \psi)$、$\varphi \to \psi$ は $\neg(\varphi \wedge \neg \psi)$、$\exists x\, \varphi$ は $\neg \forall x\, \neg \varphi$ と読みます。この定義ではモデルもフィルターも使用しません。 $\mathbf{V}$ のすべてのポーズに意味があります。

*これは定義ですか?* 最初の 2 つの節は相互に呼び出しているため、これが終了していることを確認する必要があります。条項 2 を条項 1 に入れます。$\sigma = \tau$ を決定するには、$\pi \in \sigma$ および $\pi \in \tau$ と $\pi \in \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ について質問します。それぞれが $\pi = \rho$ という質問をします。$\rho$ は $\operatorname{dom}(\sigma)$ または $\operatorname{dom}(\tau)$ です。したがって、$(\sigma, \tau)$ の質問は、$\operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ からの名前のペア $(\pi, \rho)$ のみを呼び出します。 2 つのレベルのうち大きい方が小さくなります。
$$ \max(\operatorname{level}(\pi), \operatorname{level}(\rho)) < \max(\operatorname{level}(\sigma), \operatorname{level}(\tau)) . $$ {#eq:fnam レベル}
したがって、名前のペア間の「呼び出される」関係には十分な根拠があり、1 つのペアが呼び出すペアはセットを形成します。 @thm:absm-recursion のパート 1 には、$(\sigma, \tau)$ をセット $\{p : p \Vdash^* \sigma = \tau\}$ に送信するクラス関数が 1 つだけあります。次に、条項 2 で $\in$ の $\Vdash^*$ を定義し、条項 3 ～ 5 が式の構築に続きます。 @fig:fnam-star は再帰を示します。

::: figure fig:fnam-star {fig=f9-fnam-star width=0.85}
等価性を求める再帰。ペア $(\sigma, \tau)$ の質問は、2 つのドメインの名前 $\pi$ のメンバーシップについて尋ねており、これらの質問のそれぞれは、ドメインの 2 つの名前の同等性について尋ねています。レベルが下がるため、再帰は空の名前で終了します。
:::

$=$ および $\in$ の再帰は 1 つの定義です。節 3 から 5 は、理論外の式の再帰です。式 $\varphi$ ごとに、自由変数 $p$、$\bar{\tau}$ およびポセットを含む別の式「$p \Vdash^* \varphi(\bar{\tau})$」を取得します。 5 節の量化子はすべての名前に適用されます。セクション 5.5 では、すべての $\varphi$ に対して 1 つの式が存在できない理由について説明します。

::: example ex:fnam-star-computation (3 つの条件を使用した計算)
$\mathbb{P} = \{\mathbb{1}, a, b\}$、$\tau = \{(\emptyset, a)\}$、$\check{1} = \{(\emptyset, \mathbb{1})\}$とします。 $p \Vdash^* \tau = \check{1}$を満たす条件はどれですか?

*レベル 0。* $\sigma = \tau = \emptyset$ の場合、句 1 は何も要求しません。したがって、すべての条件は $p \Vdash^* \emptyset = \emptyset$ を満たします。

*メンバーシップ* 条件 $q$ は、$\{q' \le q : q' \le a\}$ が $q$ よりも密である場合にのみ、$q \Vdash^* \emptyset \in \tau$ を満たします。これは $q = a$ にも当てはまります。 $b$ には $a$ より下に拡張子がないため、$q = b$ と $q = \mathbb{1}$ については false になります。すべての条件が $q \Vdash^* \emptyset \in \check{1}$ を満たします。

*平等。* $\pi$ は $\emptyset$ のみです。 $p = a$ の場合、2 つのメンバーシップ ステートメントはすべての $q \le a$ に一致します。 $p = b$ と $p = \mathbb{1}$ については、$q = b$ で一致しません。したがって、セクション 5.1 の表にあるように、$a$ のみが $p \Vdash^* \tau = \check{1}$ を満たします。
:::

## ルール

::: lemma lem:fnam-star-rules (⊩*のルール)
$\varphi$ を式、$\bar{\tau}$ を $\mathbb{P}$ 名とします。 $\varphi(\bar{\tau})$ を $\varphi$ と書きます。

1. $p \Vdash^* \varphi$ と $q \le p$ の場合は、$q \Vdash^* \varphi$。
2. セット $\{q \le p : q \Vdash^* \varphi\}$ が $p$ よりも密である場合は、$p \Vdash^* \varphi$ になります。
3. $p \Vdash^* \varphi$ または一部の $q \le p$ が $q \Vdash^* \neg \varphi$ を満たします。
4. $p \Vdash^* \varphi$ と $p \Vdash^* \neg \varphi$ の両方を満たす $p$ はありません。
:::

したがって、より強い条件がその逆を示さない限り、条件は $p \Vdash^* \varphi$ を満たします。

::: proof
パート 1 と 2 を式の帰納法によって証明します。最初に $\in$ について証明します。

*メンバーシップ* $q \le p$ の場合、条件 $q$ の条項 2 のセットを $E_q$ とします。続いて$E_q = \{s \in E_p : s \le q\}$。 $E_p$ が $p$ よりも下にある場合、$E_q$ は $q$ よりも下にあります。これはパート 1 です。パート 2 では $s \le p$ とします。 $q \Vdash^* \pi \in \tau$ を持つ $q \le s$ があるため、$E_q \subseteq E_p$ には $t \le q$ があります。したがって、$E_p$ は $p$ よりも下に密集しています。

*平等。* 条項 1 がすべての $q \le p$ について述べているため、パート 1 は明確です。パート 2 では、$D = \{s \le p : s \Vdash^* \sigma = \tau\}$ が $p$ よりも下に密になるようにします。 $\pi \in \operatorname{dom}(\sigma) \cup \operatorname{dom}(\tau)$ と $q \le p$ を $q \Vdash^* \pi \in \sigma$ にしましょう。 $q \Vdash^* \pi \in \tau$を見せなければなりません。各 $s \le q$ には、$t \in D$ を含む $t \le s$ があります。 $\in$ のパート 1 によって $t \Vdash^* \pi \in \sigma$ が得られ、$t \in D$ から $t \Vdash^* \pi \in \tau$ が得られます。したがって、これらの $t$ のセットは $q$ よりも下に密集しており、$\in$ のパート 2 は $q \Vdash^* \pi \in \tau$ になります。他の方向も同様です。

*否定。* パート 1 は条項 3 から明らかです。パート 2 では、$D = \{q \le p : q \Vdash^* \neg \varphi\}$ が $p$ よりも下にあるとします。ある $q \le p$ が $q \Vdash^* \varphi$ を満たすとします。 $D$ で $r \le q$ を取得します。次に、パート 1 で $\varphi$ 対 $r \Vdash^* \neg \varphi$ による $r \Vdash^* \varphi$。

*接続詞と $\forall$。* どちらの部分も、式の部分から式に進みます。 $\{q \le p : q \Vdash^* \forall x\, \varphi(x)\}$ が $p$ よりも低い場合、各名前 $\tau$ について、より大きなセット $\{q \le p : q \Vdash^* \varphi(\tau)\}$ は $p$ よりも低いです。つまり、$\tau$ ごとに $p \Vdash^* \varphi(\tau)$ になります。

*パート 3 と 4。* $p \Vdash^* \varphi$ が false であると仮定します。パート 2 では、$r \Vdash^* \varphi$ を満たす $r \le q$ がないような $q \le p$ が存在します。これは$q \Vdash^* \neg \varphi$となります。パート 4 は、$q = p$ の条項 3 です。
:::

::: lemma lem:fnam-star-derived (他の論理記号)
同じ文字を使用すると、次のようになります。

1. $\{q \le p : q \Vdash^* \varphi \text{ or } q \Vdash^* \psi\}$ が $p$ よりも密である場合に限り、$p \Vdash^* \varphi \vee \psi$。
2. $p \Vdash^* \varphi \to \psi$ は、$q \le p$ と $q \Vdash^* \varphi$ がそれぞれ $q \Vdash^* \psi$ を満たす場合に限ります。
3. $\{q \le p : q \Vdash^* \varphi(\tau) \text{ for some name } \tau\}$ が $p$ よりも密である場合に限り、$p \Vdash^* \exists x\, \varphi(x)$。
:::

::: proof
*パート 1.* 左側は、$q \Vdash^* \neg \varphi$ と $q \Vdash^* \neg \psi$ の両方を満たす $q \le p$ がないことを示しています。これを仮に $q \le p$ とします。 2 つのうち 1 つが $q$ で失敗します。たとえば、1 つ目です。次に、いくつかの $r \le q$ は $r \Vdash^* \varphi$ を満たします。したがって、セットは $p$ より下に密集しています。逆に、セットが $p$ 以下で密であるとします。また、$q \le p$ が両方を満たすものとします。 @lem:fnam-star-rules のパート 4 に対して、一部の $r \le q$ がセットに含まれています。

*パート 2.* 左側は、$q \Vdash^* \varphi$ および $q \Vdash^* \neg \psi$ を満たす $q \le p$ がないことを示しています。これを仮定して、$q \le p$ を $q \Vdash^* \varphi$ とします。 $r \Vdash^* \neg \psi$ を満たす $r \le q$ はないため、@lem:fnam-star-rules のパート 3 による $q \Vdash^* \psi$。その逆はパート 4 から続きます。

*パート 3.* 証明はパート 1 の証明であり、2 つのステートメントの代わりに、名前 $\tau$ ごとに 1 つのステートメント $\varphi(\tau)$ が含まれています。
:::

::: remark rem:fnam-kripke (直観主義的論理における同じ単語)
クリプキの直観的論理モデル [@kripke1965] も「力」という言葉を使用しています。 $p$ は知識の段階であり、$q \le p$ はその後の段階です。否定の句も同じです。後のステージで $\varphi$ を強制法しない場合、$p$ は $\neg \varphi$ を強制法します。しかし、そこでは 2 つのうちの 1 つを強制法する場合にのみ $\varphi \vee \psi$ を強制法するステージがあり、証人がいる場合にのみ $\exists x\, \varphi$ を強制法します。したがって、$\varphi \vee \neg \varphi$ は失敗する可能性があります。ここでは「$p$ よりも低い密度」で十分であり、これによりロジックが古典的になります。@lem:fnam-star-rules のパート 3 によって、各条件は $p \Vdash^* \varphi \vee \neg \varphi$ を満たします。
:::

::: check chk:fnam-star
1. $\mathbb{P} = \{\mathbb{1}, a, b\}$ にしましょう。この句を使用して、$p \Vdash^* \{(\emptyset, a)\} = \{(\emptyset, b)\}$ を含むすべての $p$ と、$p \Vdash^* \neg\, (\{(\emptyset, a)\} = \{(\emptyset, b)\})$ を含むすべての $p$ を検索します。
2. すべての名前に対して $p \Vdash^* \sigma = \sigma$ を表示します。結論: $(\sigma, r) \in \tau$ と $p \le r$ の場合は、$p \Vdash^* \sigma \in \tau$。
3. $p \Vdash^* \varphi$ の場合にのみ、$p \Vdash^* \neg \neg \varphi$ を表示します。
:::
