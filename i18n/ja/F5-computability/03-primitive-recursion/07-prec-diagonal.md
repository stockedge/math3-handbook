---
title: 「対角線の議論」
---

Ackermann-Péter 関数は、成長によって原始帰納関数を回避します。 2 番目の方法は、不等式をまったく必要としない方法です。項に番号を付け、対角線を変更します。この議論は短いので、この巻の後の各章で繰り返し説明されます。

## 用語に番号を付ける

項は有限木であるため、@prop:prec-coding のシーケンスのコードを使用して数値でコード化できます。 $[t]$ を $t$ という用語のコードとします。

- $[\operatorname{zero}] = \operatorname{code}(0)$ および $[\operatorname{succ}] = \operatorname{code}(1)$;
- $[\operatorname{proj}^k_i] = \operatorname{code}(2, k, i)$;
- $[g \circ (f_1, \dots, f_l)] = \operatorname{code}(3, [g], [f_1], \dots, [f_l])$;
- $[\operatorname{Rec}(f, g)] = \operatorname{code}(4, [f], [g])$と$[\operatorname{Rec}(a, g)] = \operatorname{code}(5, a, [g])$。

コードによってそのエントリが決定されるため、用語が異なればコードも異なります。すべての数値が項のコードであるわけではありません。$0$ は空のシーケンスをコード化し、$\operatorname{code}(2, 1, 3)$ は存在しない射影 $\operatorname{proj}^1_3$ となり、$\operatorname{code}(4, [\operatorname{zero}], [\operatorname{zero}])$ には間違ったアリティのステップが含まれます。数値 $e$ が項をコード化するかどうか、およびその項のアリティは、Go 関数 `Decode` が行うように、$e$ をデコードしてその部分をチェックすることによって決定できます。コードの各エントリはコードよりも小さいため、チェックはより小さい番号に対してのみ呼び出して終了します。引数の最初のコード $1$ は次のとおりです。
$$ [\operatorname{zero}] = 1, \quad [\operatorname{succ}] = 2, \quad [\operatorname{proj}^1_1] = 76, \quad [\operatorname{zero} \circ \operatorname{zero}] = 88, $$
続いて、$150$、$297$、$462$、$\operatorname{succ} \circ \operatorname{zero}$、$\operatorname{zero} \circ \operatorname{succ}$、$\operatorname{succ} \circ \operatorname{succ}$となります。 8 番目は $\operatorname{proj}^1_1 \circ \operatorname{zero}$ で、コードは $4\,769\,413$ です。コードは用語の深さに応じて急速に大きくなります。$\operatorname{add}$ または @prop:prec-arithmetic という用語には、$196$ 桁のコードがあります。

引数$1$の項をコード順に$f_0, f_1, f_2, \dots$とし、項の機能も$f_e$と書きます。すべての単項原始帰納関数は、一部の $e$ に対しては $f_e$ であり、実際には無限に多くの $e$ に対しては $f_e$ です。 @def:prec-primitive-recursive によるアリティ $1$ の項 $t$ があり、同じ関数の別の項として $\operatorname{proj}^1_1 \circ t$、$\operatorname{proj}^1_1 \circ (\operatorname{proj}^1_1 \circ t)$、$\dots$ があります。

::: theorem thm:prec-diagonal (Diagonal function) {lean="none: the statement uses a numbering of the primitive recursive definitions, which Mathlib does not have"}
関数 $d(e) = f_e(e) + 1$ は合計で計算可能であり、原始的な帰納的ではありません。
:::

::: proof
*プリミティブ帰納的ではありません。* $d$ がプリミティブ帰納的である場合、一部の $e$ については $d = f_e$ になります。引数 $e$ では、$f_e(e) + 1 = d(e) = f_e(e)$ が与えられますが、これは false です。

*合計で計算可能* $d(e)$ を計算するには、まず $f_e$ のコードを見つけます。$c = 0, 1, 2, \dots$ を順番にデコードし、アリティ $1$ の項をコード化するものを、カウントが $e + 1$ に達するまで数えます。 $\operatorname{succ}, \operatorname{succ} \circ \operatorname{succ}, \dots$ はアリティ $1$ の項が無限に多いため、検索は終了します。次に、$e$ の項を @alg:prec-eval で評価し、$1$ を追加します。各ステップは計算可能です。デコードでは @prop:prec-coding の関数が使用され、引数のコード化リストでのコード化項の評価は部分項の再帰です。 @prop:prec-ackermann-computable の証明と同様に、マクロ プログラムは、コードとして 1 つのレジスタに保持されている保留中のタスクのスタックを使用してこの再帰を実行できます。各タスクは引数を伴う部分項のコードであり、各項が有限ツリーであり、各再帰が固定限界まで $y$ をカウントするため、評価は終了します。したがって、$d$ は計算可能であり、$e$ ごとに定義されます。
:::

@fig:prec-diagonal は最初の 7 行を示します。各行の値はリスト内の関数の値であり、$d$ は列 $e$ の行 $e$ と一致しません。

::: figure fig:prec-diagonal {fig=f5-prec-diagonal width=1.0}
コード順のアリティ $1$ の最初の 7 項のテーブル $f_e(x)$、および $x = 0, \dots, 6$。対角線のセルは色付きで、値は $0, 2, 2, 0, 1, 0, 8$ です。最後の行は $d(x) = f_x(x) + 1$、つまり $1, 3, 3, 1, 2, 1, 9$ であり、列 $e$ の各行 $e$ とは異なります。完全なテーブルには、すべての単項プリミティブ再帰関数の行があり、$d$ はどの関数にも含まれていません。
:::

Go パッケージのテスト `TestDiagonal` は、数値を順番にデコードし、$d(e) \ne f_e(e)$ をチェックして、$x \le 3$ の値を記録します。 Figure プログラムは列 $x = 4, 5, 6$ を計算します。

## 議論が示すもの

証明では、リスト $f_0, f_1, \dots$ に関する 2 つのことを使用しました。各 $f_e$ は合計であり、関数 $(e, x) \mapsto f_e(x)$ は計算可能です。これら 2 つのプロパティを持つリストは、同じ方法で対角化できます。それで:

1. *合計計算可能な関数のすべてを含む計算可能な合計関数のリストはありません。* $(e, x) \mapsto g_e(x)$ が合計で計算可能である場合、$x \mapsto g_x(x) + 1$ は合計で計算可能であり、すべての $g_e$ とは異なります。
2. *評価器は原始帰納的ではありません。* 関数 $E(e, x) = f_e(x)$ は合計であり、計算可能です。原始帰納的であれば、$d(x) = \operatorname{succ}(E(x, x))$ になります。

ポイント 2 は、原始帰納関数が計算可能な関数のすべてではないという 2 番目の証明です。 @thm:prec-ackermann-not-pr による証明は、ギャップがどこにあるのかについて詳しく述べています。それは成長の問題であり、単一のネストされた再帰によって $A$ のギャップが埋められます。ポイント 1 では、ギャップを埋めなければ仕事は完了しないと述べています。 $A$ を初期関数に追加すると、対角引数がより大きなクラスに適用されます。合計関数の計算可能なリストを追加すると、それが再度適用されます。

抜け出す方法は全体性を放棄することです。レジスタープログラムはコード別に一覧表示でき、ユニバーサルプログラムは$x$上で$e$番目のプログラムを実行できます。このリストの場合、対角線の議論は矛盾を与えません。入力 $x$ で $x$ 番目のプログラムを $x$ で実行し、$1$ を追加するプログラム自体がリスト内にあります (番号 $e$ など)。入力 $e$ では、$e$ 上で自動的に実行されます。唯一の方法は、永久に実行されることです。その場合、方程式のどちらの側も定義されず、比較するものは何もありません。第 4 章では、無制限の検索 $\mu$ をルールに追加しますが、それが提供する機能は部分的です。第 6 章では、プログラムが停止するかどうかは決定できない、つまりリストが完成したことの代償であることが示されています。

::: check chk:prec-diagonal
1. $[\operatorname{proj}^1_1] = \operatorname{code}(2, 1, 1) = 76$ を $\operatorname{cons}(a, z) = 1 + \pi(a, z)$ と @eq:rgm-pairing で確認します。
2. $f_7 = \operatorname{proj}^1_1 \circ \operatorname{zero}$ を使用して $d(7)$ を計算します。
3. 関数 $A(n, n)$ は合計であり、計算可能です。 @thm:prec-diagonal の引数が、計算可能な関数のすべてと異なることが示されないのはなぜですか?
:::
