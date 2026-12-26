---
title: 概要
---

- 1 次言語は、定数、関数、関係記号のセットであり、各関数と関係記号にはアリティ (@def:fol-language) が付いています。変数、接続詞、$\forall$、$\exists$、$=$ は各言語で同じです。
- 用語は、ポーランド語形式 (@def:fol-term) の関数シンボルによって変数および定数シンボルから構築されます。重みのカウントは、用語に 1 つの読み方 (@thm:fol-unique-readability) があることを示します。
- 数式は、結合語と量化子 (@def:fol-formula) によって原子数式から構築され、読み方も 1 つ (@prop:fol-formula-readability) あります。部分式 $\forall x \, \psi$ または $\exists x \, \psi$ 内の $x$ の出現はバインドされており、その他はフリー (@def:fol-free-occurrence) です。文には自由な出現がありません (@def:fol-sentence)。
- 構造には空ではないユニバースと各シンボルの解釈 (@def:fol-structure) があります。テーブルは有限構造を与え、1 つの二項関係記号の構造は有向グラフです。
- Tarski の再帰では、量化子 (@def:fol-satisfaction) での各 $a$ の $s(x \mid a)$ を使用して、$\mathfrak{A} \models \varphi[s]$ を定義します。自由変数のみが問題となるため (@thm:fol-coincidence)、構造内の文は true または false になります。有限構造では、@alg:fol-eval が満足度を決定します。
- 一連の文のモデルは、それぞれの文を満たします (@def:fol-model)。 $\Gamma \models \varphi$ は、$\Gamma$ を満たす各構造と代入が $\varphi$ を満たす場合であり、有効な式が各代入 (@def:fol-consequence) の各構造に保持される場合です。文では「少なくとも $n$ 要素」と「正確に $n$ 要素」(@prop:fol-at-least-n) を言うことができます。
- 置換 $\varphi[t/x]$ は、空いている $x$ (@def:fol-term-substitution) を置き換えます。 $t$ の変数がキャプチャされない場合 (@def:fol-substitutable)、$\varphi[t/x]$ は $t$ の値について、$\varphi$ が $x$ について言うことと同じになります (@thm:fol-substitution)。最初にバインドされた変数の名前を変更する (@prop:fol-renaming) と、各置換が安全になります。
- 部分構造は量化子のない式 (@prop:fol-substructure-qf) を保持し、同型写像はすべての式 (@thm:fol-isomorphism-invariance) を保持します。したがって、$(\mathbb{Z}, <)$ と $(\mathbb{Q}, <)$ の密度のように、2 つの構造が同型ではないことを 1 つの文で示すことができます。
- 各式は、論理的には、すべての量化子が前にある式 (@thm:fol-prenex) と同等です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $c^{\mathfrak{A}}$ |構造体 $\mathfrak{A}$、$f^{\mathfrak{A}}$、$R^{\mathfrak{A}}$ 内のシンボルの解釈 | |
| $\operatorname{FV}(\varphi)$ |式内で自由に出現する変数のセット | @sec:fol-formulas |
| $t^{\mathfrak{A}}[s]$ |変数代入下の構造体の項の値 | @sec:fol-satisfaction |
| $\mathfrak{A} \models \varphi[s]$ |構造は変数割り当ての式を満たします | @sec:fol-satisfaction |
| $\Gamma \models \varphi$ | $\varphi$ は、一次論理における $\Gamma$ の結果です。 |
| $\varphi[t/x]$ |式 $\varphi$ の各自由出現の $x$ は $t$ という用語に置き換えられます。 |
| $\mathfrak{A} \cong \mathfrak{B}$ |構造は同形です | @sec:fol-isomorphism |
