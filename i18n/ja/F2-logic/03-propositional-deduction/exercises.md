---
title: 演習
---

::: exercise exr:pnd-derive-basic {level=1}
各主張の導出を与えてください。

1. $\vdash (p \wedge q) \to (p \vee q)$
2. $p \to (q \to r) \vdash q \to (p \to r)$
3. $\vdash (p \to q) \to ((q \to r) \to (p \to r))$
4. $p \vee p \vdash p$
:::

::: exercise exr:pnd-find-fault {level=1}
これらのツリーはどれも、何の仮定にも基づいて最後の式を導き出したものではありません。それぞれの欠点を見つけて、そのツリーが一連の仮定から派生したものであるかどうかを判断します。

1. $\dfrac{\dfrac{[p]^1}{p \vee q}\ {\vee}\mathrm{I}}{q \to (p \vee q)}\ {\to}\mathrm{I}^1$
2. $\dfrac{p \to q \quad q}{p}\ {\to}\mathrm{E}$
3. $\dfrac{p \vee q \quad [p]^1 \quad \dfrac{[q]^2}{p \vee q}\ {\vee}\mathrm{I}}{p}\ {\vee}\mathrm{E}^{1, 2}$
4. $\dfrac{\dfrac{[p]^1}{p \to p}\ {\to}\mathrm{I}^1 \qquad [p]^1}{(p \to p) \wedge p}\ {\wedge}\mathrm{I}$
:::

::: exercise exr:pnd-open-assumptions {level=1}
各導出の開いた仮定と、最小の $\Gamma$ で示される主張 $\Gamma \vdash \varphi$ を見つけます。

1. $\dfrac{\dfrac{p \wedge q}{p}\ {\wedge}\mathrm{E} \qquad \dfrac{r}{r \vee s}\ {\vee}\mathrm{I}}{p \wedge (r \vee s)}\ {\wedge}\mathrm{I}$、リーフ $r$ にラベル 1 が付いています。
2. $\dfrac{p \vee q \quad \dfrac{p}{q \vee p}\ {\vee}\mathrm{I} \quad \dfrac{q}{q \vee p}\ {\vee}\mathrm{I}}{q \vee p}\ {\vee}\mathrm{E}^{1, 2}$、リーフ $p \vee q$ および $p$ にラベル 1、リーフ $q$ にラベル 2 が付いています。
3. 最後のステップのない @ex:pnd-curry のツリー。
:::

::: exercise exr:pnd-negation {level=1}
直観的な導出を与える。

1. $\varphi \to \psi \vdash_{\mathrm{i}} \neg \neg \varphi \to \neg \neg \psi$
2. $\vdash_{\mathrm{i}} \neg (\varphi \leftrightarrow \neg \varphi)$
3. $\varphi \vee \psi \vdash_{\mathrm{i}} \neg (\neg \varphi \wedge \neg \psi)$
:::

::: exercise exr:pnd-distributive {level=2}
4 つの主張の直観的な導出を与えてください。

1. $\varphi \wedge (\psi \vee \chi) \vdash_{\mathrm{i}} (\varphi \wedge \psi) \vee (\varphi \wedge \chi)$、そしてその逆。
2. $\varphi \vee (\psi \wedge \chi) \vdash_{\mathrm{i}} (\varphi \vee \psi) \wedge (\varphi \vee \chi)$、そしてその逆。
:::

::: exercise exr:pnd-linear {level=2}
1. $\vdash (\varphi \to \psi) \vee (\psi \to \varphi)$を証明してください。 $\varphi$ および @prop:pnd-cut には @prop:pnd-excluded-middle を使用します。
2. 仮定 $\neg ((\varphi \to \psi) \vee (\psi \to \varphi))$ で始まり RAA で終わる 2 番目の導出を与えます。
3. この式を 2 つの命題についてのステートメントとして読んでください。一見すると驚くのはなぜですか？
:::

::: exercise exr:pnd-iff {level=2}
$\varphi \leftrightarrow \psi$ は $(\varphi \to \psi) \wedge (\psi \to \varphi)$ の略であることを思い出してください。導出:

1. $\vdash (\varphi \leftrightarrow \psi) \to (\psi \leftrightarrow \varphi)$;
2. $\varphi \leftrightarrow \psi, \psi \leftrightarrow \chi \vdash \varphi \leftrightarrow \chi$;
3. $\varphi \leftrightarrow \psi \vdash \neg \varphi \leftrightarrow \neg \psi$、RAAなし。
:::

::: exercise exr:pnd-fitch-to-tree {level=2}
これはボックス付きの線としての導出です。 1 行目のボックスは 8 行目まで、2 行目のボックスは 7 行目まで続きます。

|ライン |式 |理由 |
| --- | --- | --- |
| 1 | $(p \to q) \wedge (p \to r)$ |仮定する |
| 2 | $p$ |仮定する |
| 3 | $p \to q$ | ${\wedge}\mathrm{E}\ 1$ |
| 4 | $q$ | ${\to}\mathrm{E}\ 3, 2$ |
| 5 | $p \to r$ | ${\wedge}\mathrm{E}\ 1$ |
| 6 | $r$ | ${\to}\mathrm{E}\ 5, 2$ |
| 7 | $q \wedge r$ | ${\wedge}\mathrm{I}\ 4, 6$ |
| 8 | $p \to (q \wedge r)$ | ${\to}\mathrm{I}\ [2, 7]$ |
| 9 | $((p \to q) \wedge (p \to r)) \to (p \to (q \wedge r))$ | ${\to}\mathrm{I}\ [1, 8]$ |

1. 線を木に変えます。ツリーにはノードがいくつありますか?また、ツリーが行のリストよりも大きいのはなぜですか?
2. @ex:pnd-curry の導出をボックス付きの行として記述します。ツリーには何本の行があり、何個のノードがありますか?
:::

::: exercise exr:pnd-labels {level=2}
1. @sec:pnd-derived-rules の発言を導出の帰納法で証明します。 $(\varphi, n)$ を $D$ の開いた仮定とする。このペアを保持し、開いている $D$ の各リーフにラベル $0$ が付けられる場合、結果は同じ結論の導出になります。
2. 同じ結論と同じ未解決の仮定で、2 つの放電ルールが同じラベルを持たず、各 ${\vee}\mathrm{E}$ の 2 つのラベルが異なるように、各導出のラベルを変更できることを証明します。
3. パート 2 のラベルを変更した後、ルール名が付けられているという前提で、ラベル $n \geq 1$ の仮定がその下にラベル $n$ のルールがあるときに正確に適用されることを示します。
:::

::: exercise exr:pnd-compute {level=2 compute=true}
パッケージ example/F2/nd を使用するか、@alg:pnd-check に続く独自のチェッカーを作成します。

1. @ex:pnd-or-commute、@prop:pnd-peirce、@ex:pnd-curryの導出を文字に$p$、$q$、$r$としてテキスト形式で書いて確認します。
2. @exr:pnd-find-fault のツリーをテキスト形式で記述し、チェッカーのメッセージと回答を比較します。
3. @ex:pnd-hilbert-identityの5行を`ToND`でツリーにします。ツリーにはノードがいくつありますか?またその理由は何ですか?
:::

::: exercise exr:pnd-deduce-bound {level=3}
1. ケース 1 の 5 行が 1 回だけ書かれた場合、@thm:pnd-deduction の証明により、$m$ 行のヒルベルト導出が最大 $3m + 2$ 行の 1 つに変換されることを証明します。限界に達するのはいつですか?
2. $\varphi = p$ を使用して、$\{p, p \to q, q \to r\}$ からの導出 $p$、$p \to q$、$q$、$q \to r$、$r$ に手動で証明を適用します。結果は何行になるでしょうか?
3. @thm:pnd-deduction $k$ 回を、$\{\varphi_1, \dots, \varphi_k\}$ からの $m$ 行の導出に適用します。結果の行数の上限を指定します。
:::

::: exercise exr:pnd-hilbert-all {level=3}
公理スキーム $\varphi \wedge \psi \to \varphi$、$\varphi \wedge \psi \to \psi$、$\varphi \to (\psi \to \varphi \wedge \psi)$、$\varphi \to \varphi \vee \psi$、$\psi \to \varphi \vee \psi$、および $(\varphi \to \chi) \to ((\psi \to \chi) \to (\varphi \vee \psi \to \chi))$ によって、@def:pnd-hilbert-system のヒルベルト システムを $\wedge$、$\vee$、$\to$、および $\bot$ のすべての式に拡張します。

1. 拡張システムに対して @thm:pnd-deduction が成り立つことを示します。
2. すべての式について、$\Gamma \vdash \varphi$ の場合にのみ、拡張システムで $\Gamma \vdash_{\mathrm{H}} \varphi$ を表示します。
:::

::: exercise exr:pnd-cut-size {level=3}
1. $D$ に $d$ ノードを持たせ、$E$ に $e$ ノードを持たせ、そのうちの $k$ が開いていると、$\varphi$ が残ります。 @prop:pnd-cut の派生ノードはいくつありますか?
2. $\alpha_i = p_{i-1} \to (p_{i-1} \to p_i)$ にしましょう。 $\alpha_i$ と $p_{i-1}$ から $p_{i-1}$ の葉を 2 つ持つ $p_i$ の導出 $E_i$ を与えます。 $E_1$ を $E_2$ に切り取り、その結果を $E_3$ などに切り取ります。 $\alpha_1, \dots, \alpha_n, p_0$ から $p_n$ を導出したノードはいくつありますか?
3. $n$ のノード数が線形である同じ仮定から $p_n$ の導出を求めます。
:::

::: exercise exr:pnd-peirce-em {level=3}
$\mathrm{EM}$ をすべての式 $\alpha \vee \neg \alpha$ の集合とします。

1. $\varphi \vee \neg \varphi \vdash_{\mathrm{i}} ((\varphi \to \psi) \to \varphi) \to \varphi$を表示します。
2. $\varphi \vee \neg \varphi \vdash_{\mathrm{i}} \neg \neg \varphi \to \varphi$を表示します。
3. $\Gamma \cup \mathrm{EM} \vdash_{\mathrm{i}} \varphi$ の場合に限り、$\Gamma \vdash \varphi$ であることを証明します。 RAA の各ステップを ${\vee}\mathrm{E}$ のステップに置き換えます。
:::

::: exercise exr:pnd-glivenko-one {level=3}
3 つの古典的な法則の二重否定を直観的に導き出します。

1. $\vdash_{\mathrm{i}} \neg \neg (\neg \neg \varphi \to \varphi)$;
2. $\vdash_{\mathrm{i}} \neg \neg (((\varphi \to \psi) \to \varphi) \to \varphi)$;
3. $\vdash_{\mathrm{i}} \neg \neg ((\varphi \to \psi) \vee (\psi \to \varphi))$。
:::

::: exercise exr:pnd-gentzen {level=4 source=gentzen1935}
G. Gentzen の計算 NJ には、RAA のないこの章のルールがありますが、$\neg$ を独自の結合語として扱います。 $\neg$ のルールは、${\neg}\mathrm{I}$ ($[\varphi]$ からの $\bot$ の導出から、$\neg \varphi$ を推測) および ${\neg}\mathrm{E}$ ($\varphi$ および $\neg \varphi$ から、$\bot$ から推測) です。彼の古典的な微積分 NK では、式 $\varphi \vee \neg \varphi$ が除外の必要のない仮定として追加されます。

1. 接続詞として $\neg$ を使用すると、NJ が $\neg \varphi \to (\varphi \to \bot)$ と $(\varphi \to \bot) \to \neg \varphi$ を導き出すことを示します。したがって、NJ は RAA なしでこの章のシステムに同意します。
2. @exr:pnd-peirce-em を使用して、NK と自然演繹が同じ式を導き出すことを示します。
3. シーケンスの計算では、シーケンスの各辺の式の順序は重要ではありません。後続の $\Gamma \Rightarrow \Delta$ は、これら 3 つを含むルールによって公理 $\varphi \Rightarrow \varphi$ から導出できます。 $\varphi, \Gamma \Rightarrow \Delta$ から $\Gamma \Rightarrow \Delta, \neg \varphi$ を推測します。 $\Gamma \Rightarrow \Delta, \varphi$ から $\Gamma \Rightarrow \Delta, \varphi \vee \psi$ を推測し、$\psi \vee \varphi$ についても同様です。 $\Gamma \Rightarrow \Delta, \chi, \chi$ から $\Gamma \Rightarrow \Delta, \chi$ を推測します。 $\Rightarrow p \vee \neg p$を導き出します。なぜ導出には右側の 2 つの式が必要なのでしょうか?
:::

::: exercise exr:pnd-frege {level=4 source=frege1879}
@exr:plf-frege は、フレーゲの *Begriffsschrift* の 6 つの命題公理を $a$、$b$、$c$、$d$ の文字でリストします。 $\neg$ を $\cdot \to \bot$ と読みます。

1. フレーゲの最初の 2 つの公理は、文字の名前まで H1 と H2 です。彼の 3 番目の公理 $(d \to (b \to a)) \to (b \to (d \to a))$ が、H3 なしで H1 と H2 からヒルベルト システムで導出可能であることを示します。 @thm:pnd-deductionを使用してください。
2. 彼の 4 番目と 6 番目の公理、$(b \to a) \to (\neg a \to \neg b)$ と $a \to \neg \neg a$ が H1 と H2 から導出できることを示します。
3. 彼の 5 番目の公理は H3 です。フレーゲの公理が法ポネンによって導出される各公式は、@def:pnd-hilbert-system のヒルベルト系で導出可能であると結論付けます。
:::

::: exercise exr:pnd-glivenko {level=4 source=vandalen2013}
グリベンコの定理を証明します: $\vdash \varphi$ の場合、$\vdash_{\mathrm{i}} \neg \neg \varphi$。

1. $\neg \neg (\alpha \to \beta), \neg \neg \alpha \vdash_{\mathrm{i}} \neg \neg \beta$、$\neg \neg \alpha, \neg \neg \beta \vdash_{\mathrm{i}} \neg \neg (\alpha \wedge \beta)$、および $\neg \neg \bot \vdash_{\mathrm{i}} \bot$ を表示します。
2. 導出の帰納法によって表示: $D$ が $\Gamma$ から $\psi$ を導出する場合、$\{\neg \neg \gamma : \gamma \in \Gamma\} \vdash_{\mathrm{i}} \neg \neg \psi$。 ${\to}\mathrm{I}$ の場合は、最初に $\neg \neg \alpha \to \neg \neg \beta \vdash_{\mathrm{i}} \neg \neg (\alpha \to \beta)$ を表示します。 RAA の場合は、@chk:pnd-classical のパート 1 を使用します。
3. 定理を結論づけます。 $p \vee \neg p$ では何が得られますか?また、これを @sec:pnd-classical と比較するとどうなりますか?
:::
