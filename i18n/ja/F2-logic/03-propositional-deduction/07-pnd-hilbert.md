---
title: その他の証明システム
---

自然演繹には多くの規則と 1 つの公理、つまり仮定があります。古いスタイルの証明システムには、多くの公理と 1 つの規則があります。 1879 年の G. Frege の *Begriffsschrift* は、係数 [@frege1879] による公理のリストから公式を導き出し、この種のシステムは D. Hilbert にちなんで命名されました。このセクションでは、小さなものを示し、その演繹定理を証明し、それが自然演繹と同じ公式を導き出すことを示します。

## ヒルベルトシステム

::: definition def:pnd-hilbert-system (ヒルベルトシステム)
このセクションでは、式は変数と $\bot$ と $\to$ のみから構築され、$\neg \varphi$ は $\varphi \to \bot$ を表します。公理はすべて 3 つのスキームのインスタンスです
$$ \begin{aligned} &\mathrm{H1} \quad \varphi \to (\psi \to \varphi) \\ &\mathrm{H2} \quad (\varphi \to (\psi \to \chi)) \to ((\varphi \to \psi) \to (\varphi \to \chi)) \\ &\mathrm{H3} \quad \neg \neg \varphi \to \varphi \end{aligned} $$
そして 1 つのルールは手口です。$\varphi \to \psi$ と $\varphi$ から $\psi$ を推測します。集合 $\Gamma$ からのヒルベルト導出は、式 $\varphi_1, \dots, \varphi_m$ の有限リストです。その中の各 $\varphi_i$ は、公理である $\Gamma$ のメンバーであるか、または $\varphi_j$ および $\varphi_k$ から $j, k < i$ への法ポネンが続きます。ここでの modus ponens は $\varphi_j = \varphi_k \to \varphi_i$ を意味します。 $\Gamma$ からのヒルベルト導出の一部が $\varphi$ で終わる場合は、$\Gamma \vdash_{\mathrm{H}} \varphi$ と書きます。これは **ヒルベルト システム**です。
:::

::: lean def:pnd-hilbert-system
:::

ヒルベルト導出はツリーではなくリストであり、何も排出されることはありません。行はコピーされずに何度も使用できます。その代償として、たとえ小さな式であっても導出を見つけることが困難になります。

::: example ex:pnd-hilbert-identity (アイデンティティ)
$\vdash_{\mathrm{H}} \varphi \to \varphi$、@fig:pnd-hilbertの5行で。 1 行目は $\psi = \varphi \to \varphi$ と $\chi = \varphi$ の H2 です。 2 行目は $\psi = \varphi \to \varphi$ の H1 です。 Modus ponens は行 3 を与え、行 4 は $\psi = \varphi$ の H1 であり、Modus ponens は行 5 を与えます。自然演繹では、同じ式が 1 ステップかかります。
:::

::: figure fig:pnd-hilbert {fig=f2-pnd-hilbert width=0.95}
ヒルベルト システムの式 $\varphi \to \varphi$ (左) とその理由を 5 行で示し、自然演繹法 (右) の ${\to}\mathrm{I}$ の 1 ステップ。図のプログラムは、公理の各行をそのスキームと照合し、法概念の各行を引用した 2 行と照合します。
:::

## 演繹定理

ルール ${\to}\mathrm{I}$ は、仮定 $\varphi$ からの導出を $\varphi \to \psi$ の導出に変換します。ヒルベルト システムにはそのような規則はありませんが、そのすべての導出に関する定理、**演繹定理** によって同じ効果が得られます。

::: theorem thm:pnd-deduction (演繹定理)
式の各セット $\Gamma$ とすべての式 $\varphi$ および $\psi$: $\Gamma \vdash_{\mathrm{H}} \varphi \to \psi$ の場合のみ $\Gamma \cup \{\varphi\} \vdash_{\mathrm{H}} \psi$。
:::

::: proof
$\Gamma \vdash_{\mathrm{H}} \varphi \to \psi$ の場合、$\varphi$ および $\psi$ の行を $\varphi \to \psi$ の派生に追加します。 2 番目は手口が続きます。これにより、$\Gamma \cup \{\varphi\} \vdash_{\mathrm{H}} \psi$ が得られます。

逆に、$\psi_1, \dots, \psi_m$ を $\Gamma \cup \{\varphi\}$ からのヒルベルト導出とする。 $i$ の強い帰納法によって、各 $i$ の $\Gamma \vdash_{\mathrm{H}} \varphi \to \psi_i$ が示されます。 3つのケースがあります。

1. $\psi_i = \varphi$。この場合、$\varphi \to \psi_i$ は $\varphi \to \varphi$ となり、@ex:pnd-hilbert-identity は何の仮定にも基づいて導出されません。
2. $\psi_i$ は、公理または $\Gamma$ のメンバーです。 $\psi_i$、次に H1 による $\psi_i \to (\varphi \to \psi_i)$、次に法ポネンによる $\varphi \to \psi_i$ の 3 つの行により、$\Gamma$ から $\varphi \to \psi_i$ が導出されます。
3. $\psi_i$ は、$\psi_j = \psi_k \to \psi_i$ および $\psi_k$ から $j, k < i$ に続きます。帰納法の仮説により、$\Gamma \vdash_{\mathrm{H}} \varphi \to (\psi_k \to \psi_i)$と$\Gamma \vdash_{\mathrm{H}} \varphi \to \psi_k$。 2 つの導出を順番に記述し、H2 のインスタンス $(\varphi \to (\psi_k \to \psi_i)) \to ((\varphi \to \psi_k) \to (\varphi \to \psi_i))$ と 2 つのステップの法ポネンを追加します。最後の行は$\varphi \to \psi_i$です。

$i = m$ の場合、$\Gamma \vdash_{\mathrm{H}} \varphi \to \psi$ になります。
:::

::: lean thm:pnd-deduction
:::

証明はアルゴリズムです。$\Gamma \cup \{\varphi\}$ からの $m$ 行の導出を $\Gamma$ からの $\varphi \to \psi$ の 1 つに変換し、examples/F2/nd の関数 `Deduce` がそれを実行します。ケース 2 と 3 では各行に 3 行が追加され、ケース 1 では 5 行が 1 回追加されるため、結果には最大 $3m + 2$ 行 (@exr:pnd-deduce-bound) が含まれます。演繹定理は、H1 と H2 が公理である理由です。ケース 2 には H1 が必要で、ケース 3 には H2 が必要で、ケース 1 には両方が必要です。

## 2 つのシステムは一致します

ヒルベルト システムを、同じ公式を持つ自然演繹の一部と比較します。各式が変数から構築される導出と、$\bot$ と $\to$ では、ルール ${\to}\mathrm{I}$、${\to}\mathrm{E}$、${\bot}\mathrm{E}$、および RAA のみを使用できます。一方向では、翻訳はアルゴリズムです。

::: algorithm alg:pnd-hilbert-to-nd (ヒルベルト導出からツリーへ)
入力: $\Gamma$ からのヒルベルト導出 $\varphi_1, \dots, \varphi_m$ と各行の理由。出力: 各行のツリー $T_i$。

1. $i = 1, \dots, m$の場合:
2. $\varphi_i \in \Gamma$ の場合: $T_i$ を、ラベル $0$ を持つリーフ $\varphi_i$ にします。
3. $\varphi_i$ が公理の場合: $T_i$ をそれに対する @ex:pnd-h1、@ex:pnd-h2、または @prop:pnd-double-negation の導出とします。
4. $\varphi_i$ が $\varphi_j = \varphi_k \to \varphi_i$ および $\varphi_k$ から派生する場合: $T_j$ および $T_k$ を前提として、$T_i$ を ${\to}\mathrm{E}$ とします。
5. $T_m$を返す
:::

プログラムはアルゴリズムを 1 行ずつ実行します。関数 `axiomND` は、ステップ 3 の 3 つの導出を構築します。

```go file=examples/F2/nd/hilbert.go region=hilbert-to-nd
nd := make([]*Derivation, len(lines))
for i, l := range lines {
    switch l.Why {
    case "hyp":
        nd[i] = &Derivation{Rule: "hyp", Labels: []int{0}, Concl: l.F}
    case "mp":
        nd[i] = &Derivation{Rule: "impE", Concl: l.F, Sub: []*Derivation{nd[l.From[0]], nd[l.From[1]]}}
    default:
        nd[i] = axiomND(Norm(l.F), l.Why)
    }
}
return nd[len(nd)-1]
```

::: theorem thm:pnd-hilbert-equivalent (2 つのシステムは一致します)
$\Gamma$ と $\varphi$ を変数から構築し、$\bot$ を $\to$ で構築します。次に、自然演繹で $\varphi$ の導出があり、すべての式が同じ方法で構築され、その公開仮定が $\Gamma$ に式を持つ場合に限り、$\Gamma \vdash_{\mathrm{H}} \varphi$ になります。
:::

::: proof
$\varphi_1, \dots, \varphi_m$ を $\Gamma$ からのヒルベルト導出とする。 $i$ に対する強い帰納法によって、@alg:pnd-hilbert-to-nd のツリー $T_i$ が $\varphi_i$ の派生であり、その公開仮定が $(\gamma, 0)$ と $\gamma \in \Gamma$ のペアであることを示します。 $\Gamma$ のメンバーにとって、これは明らかです。公理の場合、$T_i$ は未解決の仮定を持たない導出です。手法については、$T_j$ と $T_k$ は帰納法の仮説による導出であり、${\to}\mathrm{E}$ は何も放電せず、$T_i$ の公開仮定は $T_j$ と $T_k$ の公開仮定です。 $T_i$ の式は公理と $\Gamma$ の式から構築されており、変数と $\bot$ と $\to$ から構築されています。

逆に、導出に関する帰納法 (@lem:pnd-induction-derivations) によって、そのような各導出 $D$ または $\psi$ と、$D$、$\Delta \vdash_{\mathrm{H}} \psi$ の開いた仮定の式を含む各セット $\Delta$ が示されることを示します。

1. $D$ はリーフ $\psi$ です。次に、$\psi \in \Delta$、そして 1 行の $\psi$ がヒルベルト導出です。
2. $D$ は、$\alpha \to \psi$ と $\alpha$ からの ${\to}\mathrm{E}$ で終わります。両方の前提の開いた仮定は $\Delta$ にあるため、$\Delta \vdash_{\mathrm{H}} \alpha \to \psi$ と $\Delta \vdash_{\mathrm{H}} \alpha$、および法は $\psi$ になります。
3. $D$ は ${\to}\mathrm{I}^n$、$\psi = \alpha \to \beta$ で終わります。ペア $(\alpha, n)$ のみが放電されるため、前提の開いた仮定は $\Delta \cup \{\alpha\}$ にあります。したがって、$\Delta \cup \{\alpha\} \vdash_{\mathrm{H}} \beta$、@thm:pnd-deduction は $\Delta \vdash_{\mathrm{H}} \alpha \to \beta$ になります。
4. $D$ は ${\bot}\mathrm{E}$ で終わります。次に$\Delta \vdash_{\mathrm{H}} \bot$。 H1 のインスタンス $\bot \to (\neg \psi \to \bot)$ ($\bot \to \neg \neg \psi$) を追加します。 modus ponens は $\neg \neg \psi$ を与え、modus ponens を使用した H3 は $\psi$ を与えます。
5. $D$ は $\mathrm{RAA}^n$ で終わります。ケース 3 と同様に、$\Delta \cup \{\neg \psi\} \vdash_{\mathrm{H}} \bot$、つまり $\Delta \vdash_{\mathrm{H}} \neg \psi \to \bot$、つまり $\neg \neg \psi$ です。次に、H3 と法 ponens は $\psi$ を与えます。

$\Delta = \Gamma$ および $D$ の場合、$\varphi$ の派生は $\Gamma \vdash_{\mathrm{H}} \varphi$ になります。
:::

::: lean thm:pnd-hilbert-equivalent
:::

@alg:pnd-hilbert-to-nd を変換すると、2 回使用される行は 2 回コピーされるため、ツリーが行のリストよりもはるかに大きくなる可能性があります。逆の方向では、演繹定理によりリストが長くなる可能性があります。${\to}\mathrm{I}$ を使用するたびにリストが 3 倍になります。 @exr:pnd-hilbert-all は、より多くの公理によってヒルベルト システムを $\wedge$ および $\vee$ に拡張します。

## シークエント

自然演繹と同じ研究で、G. ゲンツェンは証明システムの 3 番目の形式である順序計算 [@gentzen1935] を導入しました。後続の $\Gamma \Rightarrow \Delta$ は、数式の有限リストのペアであり、「$\Gamma$ のすべての数式が成立する場合、$\Delta$ の一部の数式が成立する」と読み取られます。そのルールは両側に作用します。各接続詞には、それを左側に導入するルールと右側に導入するルールがあり、接続詞を削除するルールはありません。 1 つのルール、cut は式を削除します。$\Gamma \Rightarrow \Delta, \varphi$ と $\varphi, \Gamma \Rightarrow \Delta$ から、自然演繹の @prop:pnd-cut と同様に、$\Gamma \Rightarrow \Delta$ が得られます。ゲンツェンは、各導出をカットすることなく書き換えることができることを証明しました。この場合、導出内の各式は結論の式の部分式となり、命題論理における導出の探索が有限になります。 F13 はこの定理に戻ります。

::: check chk:pnd-hilbert
1. $(p \to q) \to (r \to (p \to q))$ はどのスキームに一致しますか?
2. $\varphi \to \psi, \psi \to \chi \vdash_{\mathrm{H}} \varphi \to \chi$ を表示するには、@thm:pnd-deduction を使用します。
3. $\neg \neg p \to p$ は、H3 なしのヒルベルト系で @thm:pnd-hilbert-equivalent と @sec:pnd-classical によって導出できますか?
:::
