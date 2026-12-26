---
title: スコットの定理
---

ゲーデルクラスの$\mathbf{L}$はZFC、GCHを満たし、最小インナーモデルです。セクション 3.5 では、公理として $\mathbf{V} = \mathbf{L}$ を採用すべきかどうかを尋ねました。 1961 年にデイナ スコットは、これに対する強力な反論 [@scott1961] を発見しました。すべての作業はすでに完了しているので、証明は簡単です。

::: theorem thm:msbl-scott (スコット)
測定可能な基数がある場合は、$\mathbf{V} \ne \mathbf{L}$ になります。
:::

::: proof
可測基数があり、$\mathbf{V} = \mathbf{L}$ であると仮定します。 $\kappa$ を *最小* の測定可能な基数とします。 $\kappa$ に対して非プリンシパル $\kappa$ 完全限外フィルターを適用し、$j : \mathbf{V} \to M$ を @thm:msbl-embedding の埋め込みとします。

クラス $M$ は内部モデルです。 @thm:cstr-minimal によって、$\mathbf{L} \subseteq M$ になります。つまり、$\mathbf{V} = \mathbf{L} \subseteq M \subseteq \mathbf{V}$、および$M = \mathbf{V}$です。

「$\kappa$ は最も測定不可能な基数である」という文は、$\mathbf{V}$ に当てはまります。要素性により、「$j(\kappa)$ は最も測定不可能な基数である」は $M$ に当てはまります。しかし、$M = \mathbf{V}$。したがって、$j(\kappa)$ は最も測定不可能な基数であり、$j(\kappa) = \kappa$ です。これは $j(\kappa) > \kappa$ と矛盾します。
:::

@fig:msbl-scott は、$M$ を観察する 2 つの方法と、それらが適合しない理由を示しています。証明の別の終端も可能です。つまり、$M = \mathbf{V}$ は、@prop:msbl-closure の $U \notin M$ と矛盾します。このバージョンには最低限の基数は必要ありませんが、その命題のより長い証明が必要です。

::: figure fig:msbl-scott {fig=f9-msbl-scott width=0.8}
矛盾です。 $\mathbf{V} = \mathbf{L}$ では、$\mathbf{V}$ 以外の内部モデルを入れる余地がないため、$M = \mathbf{V}$ になります。次に、$\kappa$ と $j(\kappa)$ は両方とも測定不可能な基数であり、$\kappa < j(\kappa)$ です。
:::

証明では、要素性の有限個のインスタンスが使用されます。つまり、$M$ は、$\mathbf{L} \subseteq M$ の証明に必要な ZF の有限個の公理と、可測基数に関する 1 つのステートメントを満たします。

## 定理が L について何を示しているか

この定理は $\mathbf{V}$ に関するものですが、仮説がなければ $\mathbf{L}$ にも結果が生じます。

::: corollary cor:msbl-l (L には測定可能な基数がありません)
ZF は、$\mathbf{L}$ で「測定可能な基数は存在しない」が真実であることを証明しました。したがって、ZFC が一貫している場合、「測定可能な基数は存在しない」という公理を備えた ZFC は一貫しています。
:::

::: proof
ZFC の公理と文 $\mathbf{V} = \mathbf{L}$ は $\mathbf{L}$ で真です。したがって、ZFC が $\mathbf{V} = \mathbf{L}$ から証明したことはすべて $\mathbf{L}$ にも当てはまり、@thm:msbl-scott はそのような結果になります。 2 番目のクレームは @thm:absm-relative-consistency から続きます。
:::

ここで、$\kappa$ が、通常の限外フィルター $U$ を使用して $\mathbf{V}$ で測定可能であるとします。この場合、$\kappa$ は $\mathbf{L}$ の順序数であり、@prop:gchl-inaccessible により、$\mathbf{L}$ ではアクセスできなくなります。アクセス不可能であることは $\mathbf{L}$ まで下がりますが、測定可能であることはそうではありません。何が失われているのでしょうか？セット $U \cap \mathbf{L}$ は、$\mathbf{L}$ の $\kappa$ のサブセットに対する非主限外フィルターのプロパティを持ちます。ただし、$\mathbf{L}$ の要素ではありません。測定可能な基数を持つ内部モデルが必要な場合は、それに $U$ を入れる必要があります。$\kappa$ は $\mathbf{L}[U]$ (@exr:msbl-l-of-u) で測定可能です。

::: example ex:msbl-l-of-real (小さなセットは役に立たない)
$\kappa$ を測定可能とし、$a$ を実数、または $V_\kappa$ 内のその他のセットとします。続いて$\mathbf{V} \ne \mathbf{L}[a]$。これを確認するには、$j : \mathbf{V} \to M$ を $\kappa$ の限外フィルターの埋め込みとします。 @lem:msbl-critical のパート 3 により、$a = j(a) \in M$ になります。 @thm:cstr-l-of-a により、$a$ を含む各内部モデルには $\mathbf{L}[a]$ が含まれます。したがって、$\mathbf{V} = \mathbf{L}[a]$ の場合は、$M = \mathbf{V}$、@prop:msbl-closure のパート 3 に対してです。
:::

したがって、測定可能な基数は $\mathbf{L}$ から遠く離れています。 $V_\kappa$ に 1 つの実数または 1 つのセットを追加しても、$\mathbf{L}$ から $\mathbf{V}$ に到達することはできません。次のセクションでは、実数セットでは距離がはるかに低く見えることを示します。

スコットの定理は、$\mathbf{V} = \mathbf{L}$ が偽であるとは言えません。 2 つのステートメントは相互に排除しており、そのうちの 1 つだけを受け入れることができると述べています。可測基数を受け入れる場合は、$\mathbf{V} = \mathbf{L}$ を拒否します。 $\mathbf{V} = \mathbf{L}$ を受け入れる場合、ウラムの質問の答えは「いいえ」になります。

::: check chk:msbl-scott
1. 証明には最小の測定可能な基数が使用されます。測定可能な $\kappa$ を取得するとします。どの場所で証明が失敗しますか?
2. $N$を内部モデルとする。 $\mathbf{V}$ には測定可能な基数があり、$N$ には測定可能な基数が存在しないという可能性はありますか?そしてその逆は？
3. $\mathbf{V} = \mathbf{L}$ と仮定します。 $\operatorname{Ult}(\mathbf{V}, U)$ の中で十分に根拠のある超大国はどれですか?
:::
