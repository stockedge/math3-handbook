---
title: 概要
---

- 証明システムにはアルゴリズムがチェックできる有限の証明があり、健全で完全なものでなければなりません (@sec:pnd-why)。テーブルには $2^n$ 行があり、量化子の形式がなく、証明が短い場合があります。
- 導出は、推論ルール (@def:pnd-rule、@def:pnd-derivation) によって構築された式のツリーです。ラベルはルールがどの仮定を適用するかを記録し、未解決の仮定はその他の仮定です (@def:pnd-open-assumption)。 $\Gamma \vdash \varphi$ は、$\varphi$ の導出のすべての未解決の仮定が $\Gamma$ (@def:pnd-derivable) にあることを意味します。
- 各接続詞には導入規則と削除規則 (@fig:pnd-rule-chart) があります。 ${\to}\mathrm{I}$ は仮定を導き出し、${\to}\mathrm{E}$ は手口、${\vee}\mathrm{E}$ は事例による証明、${\bot}\mathrm{E}$ は $\bot$ からの式を結論付けます。 $\neg \varphi$ は $\varphi \to \bot$ を表し、$\varphi \leftrightarrow \psi$ は 2 つの意味の結合を表します。
- ルール RAA は、$\neg \varphi$ からの $\bot$ の導出から $\varphi$ を導出します。それを使用して、$\varphi \vee \neg \varphi$、$\neg \neg \varphi \to \varphi$、およびパースの法則 (@prop:pnd-excluded-middle、@prop:pnd-double-negation、@prop:pnd-peirce) を導き出します。これがないと、直感的なロジック (@def:pnd-intuitionistic) が得られ、$\neg \neg (p \vee \neg p)$ は導出されますが、$p \vee \neg p$ は導出されません。
- 導出に関する定理は、導出に関する帰納法 (@lem:pnd-induction-derivations): 弱化、使用される仮定の有限性、カット、および $\Gamma \cup \{\varphi\} \vdash \psi \iff \Gamma \vdash \varphi \to \psi$ (@prop:pnd-weakening、@prop:pnd-finite-assumptions、@prop:pnd-cut、@prop:pnd-move-assumption) によって証明されます。モーダス トーレンスやド モルガンの法則 (@prop:pnd-de-morgan) などの派生ルールは、派生の短縮形です。
- ヒルベルト システムには 3 つの公理スキームと法係数 (@def:pnd-hilbert-system) があります。その演繹定理 (@thm:pnd-deduction) は正確に H1 と H2 を必要とし、自然演繹 (@thm:pnd-hilbert-equivalent、@alg:pnd-hilbert-to-nd) と同じ式を $\to$ と $\bot$ で導き出します。
- @alg:pnd-check は、ルートからラベルのスコープまでの導出を線形時間 (@prop:pnd-check) でチェックします。ボックスを含む番号付きの行のレイアウトには、ツリーと同じ情報が含まれます。
- Lean ではルールは用語です。${\to}\mathrm{I}$ は `fun`、${\to}\mathrm{E}$ はアプリケーション、RAA は `Classical.byContradiction` (@sec:pnd-lean) です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Gamma \vdash \varphi$ | $\varphi$ は、自然演繹で $\Gamma$ から導出されます。 |
| $\vdash \varphi$ | $\varphi$ は仮定なしで導出されます | |
| $\Gamma \vdash_{\mathrm{i}} \varphi$ | $\varphi$ は、RAA なしで $\Gamma$ から導出可能です。 |
| $\Gamma \vdash_{\mathrm{H}} \varphi$ | $\varphi$ は、ヒルベルト システムの $\Gamma$ から導出されます。 |
