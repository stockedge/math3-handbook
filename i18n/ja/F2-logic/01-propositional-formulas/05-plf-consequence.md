---
title: 満足度と結果
---

F1 は数式に関して 2 つの質問をしました。数式はテーブルのすべての行で true ですか?前提が成り立つ各行に結論が成り立つでしょうか?このセクションでは、数式のセットを求めますが、その数式は無限である可能性があります。 2 つの質問は、満足可能性に関する 1 つの質問になります。

## 満足できるセット

::: definition def:plf-satisfiable (満足できる)
$\Gamma$ を一連の式とします。真理値の割り当て $v$ は、各 $\varphi \in \Gamma$ の $\overline{v}(\varphi) = 1$ のときに $\Gamma$ を *満たします。集合 $\Gamma$ は、何らかの真理の割り当てがそれを満足する場合**満足**であり、それ以外の場合は満足されません。集合 $\{\varphi\}$ のとき、式 $\varphi$ が成り立ちます。
:::

::: lean def:plf-satisfiable
:::

セット $\{p \to q, \ q \to r, \ p\}$ は、$p = q = r = 1$ によって満たされます。 $\{p, \neg p\}$のセットはありません。数式が F1 の意味で矛盾している場合、つまりテーブルのすべての行が false である場合、その式は正確には満たされません。無限集合は満たされないが、その有限部分集合はそれぞれ満たされる可能性があるでしょうか?第 4 章では、それが不可能であることを証明します。一連の式は、その有限部分集合のそれぞれが満たされる場合には満たされます。それが命題論理のコンパクト性定理です。

## 結果

::: definition def:plf-consequence (意味上の帰結)
$\Gamma$ を一連の式、$\varphi$ を式とします。次に、$\varphi$ は、$\Gamma$ を満たす各真理の割り当てが $\varphi$ も満たす場合、$\Gamma$ の **意味論的な結果** であり、$\Gamma \models \varphi$ と書かれます。 $\{\psi_1, \dots, \psi_n\} \models \varphi$ の場合は $\psi_1, \dots, \psi_n \models \varphi$、$\varnothing \models \varphi$ の場合は $\models \varphi$ と書きます。
:::

::: lean def:plf-consequence
:::

各代入は $\varnothing$ を満たすため、ステートメント $\models \varphi$ は、各代入が $\varphi$ を満たすことを示します。 したがって、$\models \varphi$ は、$\varphi$ がトートロジー (@def:tautology) であることを示します。同様に、$\varphi \equiv \psi$ は、$\varphi \models \psi$ および $\psi \models \varphi$ の場合、正確に $\models (\varphi \leftrightarrow \psi)$ の場合に当てはまります。記号 $\models$ はメタ言語の記号です。 $\Gamma \models \varphi$ は、真または偽の $\Gamma$ および $\varphi$ に関するステートメントであり、式ではありません。

::: example ex:plf-consequence (影響の連鎖)
$\Gamma = \{p \to q, \ q \to r\}$ と $\varphi = p \to r$ とします。 $p$、$q$、$r$ には 8 つの割り当てがあります。それぞれを $p$、$q$、および $r$ の値の文字列として書き込み、101 が $p$ と $r$ に値 1 を与えるようにします。 $\Gamma$ を満たす割り当ては、000、001、011、および 111 です。 $\varphi$ を満たす割り当ては、 $p = 0$ または $r = 1$: 000、001、010、011、101、および 111。最初のセットは 2 番目のセットの内側にあるため、$\Gamma \models \varphi$。 @fig:plf-consequence-sets は 2 つのセットを描画します。
:::

::: figure fig:plf-consequence-sets {fig=f2-plf-consequence-sets width=0.95}
$p$、$q$、$r$ への 8 つの割り当て。それぞれ $p$、$q$、および $r$ の値として書き込まれます。内側の領域には $\Gamma = \{p \to q, q \to r\}$ を満たす割り当てが保持され、中央の領域には $\varphi = p \to r$ を満たす割り当てが保持されます。内側の領域は中央の領域の内側にあり、これが $\Gamma \models \varphi$ を意味します。
:::

$\Gamma$ が大きいほど、割り当てのセットが少なくなるため、より多くの結果が生じます。 $\Gamma$ が満足できない場合、そのセットは空であり、すべての $\varphi$ は $\Gamma$ の結果です。

## 結果と不満足

::: proposition prop:plf-consequence-unsat (矛盾による結果)
$\Gamma \cup \{\neg \varphi\}$ が満足できない場合に限り、$\Gamma \models \varphi$。
:::

::: proof
$\Gamma \models \varphi$ を仮定し、$v$ が $\Gamma$ を満たすようにします。すると、$\overline{v}(\varphi) = 1$なので、$\overline{v}(\neg \varphi) = 0$となり、$v$は、$\Gamma \cup \{\neg \varphi\}$を満たしません。したがって、このセットを満たす割り当てはありません。

逆に、$\Gamma \cup \{\neg \varphi\}$ が満たされないと仮定し、$v$ が $\Gamma$ を満たすようにします。すると、$v$ は $\neg \varphi$ を満たさないので、$\overline{v}(\neg \varphi) = 0$ と $\overline{v}(\varphi) = 1$ になります。つまり$\Gamma \models \varphi$。
:::

::: lean prop:plf-consequence-unsat
:::

これは、式に関する事実として、F1、セクション 3.4 の矛盾による証明です。$\varphi$ が $\Gamma$ から導かれることを示すには、$\neg \varphi$ を追加し、それらのすべてを満たす代入がないことを示します。特に、$\varphi$ は、まさに $\neg \varphi$ が満たされない場合のトートロジーです。したがって、充足可能性を決定するプログラムは、結果とトートロジーも決定します。第 2 章ではそのようなプログラムを構築します。

::: proposition prop:plf-semantic-deduction (意味推論)
$\Gamma \models (\varphi \to \psi)$ の場合に限り、$\Gamma \cup \{\varphi\} \models \psi$。
:::

::: proof
$\Gamma \cup \{\varphi\} \models \psi$ を仮定し、$v$ が $\Gamma$ を満たすようにします。 $\overline{v}(\varphi) = 0$の場合は$\overline{v}(\varphi \to \psi) = 1$。 $\overline{v}(\varphi) = 1$ の場合、$v$ は $\Gamma \cup \{\varphi\}$ を満たすため、$\overline{v}(\psi) = 1$ と再び $\overline{v}(\varphi \to \psi) = 1$ になります。

逆に、$\Gamma \models (\varphi \to \psi)$ と仮定し、$v$ が $\Gamma \cup \{\varphi\}$ を満たすものとします。次に、$\overline{v}(\varphi \to \psi) = 1$ と $\overline{v}(\varphi) = 1$、つまり $\overline{v}(\psi) = 1$ by @eq:plf-truth-functions です。
:::

::: lean prop:plf-semantic-deduction
:::

命題は仮説を結論に移し、また元に戻します。 F1 の「$\varphi$ の場合、$\psi$」の証明は、$\varphi$ を仮定し、$\psi$ を証明しました。命題は、この方法が数式に対して正しいことを示しています。第 3 章では、演繹定理である導出について同じ事実を証明します。

## 有効な引数

F1 は、すべての前提条件が true (@def:stmt-valid-argument) である各行で $B$ が true の場合に、前提条件 $A_1, \dots, A_n$ と結論 $B$ を含む引数を呼び出しました。この章の文言では、この引数はまさに次の場合に有効です。
$$ A_1, \dots, A_n \models B . $$
@prop:plf-semantic-deduction を $n$ 回適用すると、これは $\models A_1 \to (A_2 \to \dots (A_n \to B) \dots)$ のときに正確に当てはまります。したがって、手口は $p, \ p \to q \models q$ という事実であり、@ex:plf-consequence の連鎖は、「$p$ の場合は $q$、$q$ の場合は $r$、つまり $p$ の場合は $r$」という事実であり、有効な引数です。結果は、ある意味では有効な引数よりも一般的です。$\Gamma$ は無限になる可能性があります。第 4 章で無限集合に戻ります。

::: check chk:plf-consequence
1. $\{p \vee q, \ \neg p, \ \neg q\}$ は満足できますか? $\{p \vee q, \ p \to r, \ q \to r, \ \neg r\}$ですか？
2. $p \vee q, \ \neg p \models q$の場合と$p \to q \models q \to p$の場合を決定します。失敗したものには、それを示す課題を与えます。
3. $\models p \vee \neg p$ を示すには、@prop:plf-consequence-unsat を使用します。
:::
