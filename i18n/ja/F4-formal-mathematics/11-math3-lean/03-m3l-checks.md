---
title: 小切手
---

ネクタイは名前以上のものを約束します。学校および学部レベルでは、結合宣言には、@def:tac-standard-axioms の 3 つの標準公理のみを使用する完全な証明が必要です。プログラムは変更のたびにこれをチェックします。

## 公理と申し訳ありません

プログラム `lake exe checkaxioms` はライブラリをインポートし、パッケージの各宣言の公理を収集します。宣言で `propext`、`Classical.choice`、`Quot.sound` を超える公理を使用すると失敗します。公理 `sorryAx`、つまり `sorry` のトレースは、ラベルを持たない `Exercises` の宣言内、つまりスタブ内でのみ許可されます。

::: proposition prop:m3l-axioms-check (What checkaxioms accepts) {lean="none: a fact about a tool, not a statement in Lean"}
$d$ をメイン ライブラリまたは `Solutions` の宣言とします。次に、`#print axioms d` がリストする各公理が `propext`、`Classical.choice`、`Quot.sound` のいずれかである場合、`checkaxioms` は $d$ を受け入れます。
:::

::: proof
コマンド `#print axioms` は、$d$ で Lean の関数 `collectAxioms` を呼び出し、その結果を出力します。プログラム `checkaxioms` は、$d$ と $d$ が使用するすべてのものを保持する環境で、$d$ で同じ関数を呼び出すため、同じリストを取得します。次に、リストに許可されていない公理 $a$ がある場合、$d$ を拒否します。 `Exercises` の外では、$a$ が 3 つの標準公理の 1 つである場合にのみ許可されます。したがって、印刷されたリストに別の公理がある場合、$d$ は正確に拒否されます。
:::

テスト ライブラリには、`sorry` を含む定理が 1 つと、追加の公理が含まれる定理が 1 つあり、プログラムはこれらをレポートします。

```text
Math3Test.double_ne_one (Math3Test) uses [Math3Test.fixtureAxiom]
Math3Test.fixtureAxiom (Math3Test) uses [Math3Test.fixtureAxiom]
Math3Test.open_case (Math3Test) uses [sorryAx]
checkaxioms: 26 declaration(s) checked, 3 use an axiom that is not allowed
```

公理はそれ自体に依存するため、テストの公理も報告されます。それほど明白ではない公理もあります。戦術 `native_decide` はコンパイルされたコードを実行し、その答えを信頼します。Lean はこの信頼を公理として記録します。

```lean
theorem two_pow_ten : (2 : ℕ) ^ 10 = 1024 := by
  native_decide

#print axioms two_pow_ten
```

```text
'two_pow_ten' depends on axioms: [propext, two_pow_ten._native.native_decide.ax_1_1]
```

したがって、`checkaxioms` は `native_decide` を拒否します。戦術 `decide` は、`propext` を唯一の公理としてカーネル内で同じ事実を証明します。

## 輸入品

プログラム `lake exe checkimports` は、各ファイルの `import` 行を読み取り、`volumes.json` と照合します。ソース テキストのみを読み取るため、ビルドの前に 2 秒以内に実行されます。ボリュームのファイルは、Lean、Mathlib、Core、それ自体のボリューム、およびそのボリュームが必要とするボリュームを、直接または他のボリュームを介してインポートできます。 `Mathlib` のすべてをインポートするファイルはなく、`Exercises` または `Solutions` をインポートするメイン ライブラリもありません。テストには、これらのルールを意図的に破る 3 つのファイルが含まれています。それらについて、プログラムは 8 つの問題を報告します。そのうちの 1 つは次のとおりです。

```text
Math3/A1/Bad.lean: import Mathlib: import the narrow Mathlib modules, not `Mathlib`
Math3/A1/Bad.lean: import Math3.A2.Basic: A1 does not require A2 in volumes.json
Math3/Core/Bad.lean: import Math3.F1.Basic: Math3.Core imports only Lean, Std, Batteries and Mathlib
```

## 黄金の試練

プログラム `bookexport` 自体はテストが必要です。 *ゴールデン テスト* は、固定入力でプログラムを実行し、その出力をリポジトリに保存されているファイル (ゴールデン ファイル) と比較します。入力はテスト モジュール `Math3Test.Fixture` で、各ステータスの宣言が 1 つあり、ゴールデン ファイルは `tests/golden/fixture.json` です。プログラムはタイムスタンプを書き込まず、エントリをソートするため、同じ入力からバイトごとに同じファイルが得られます。誰かが同じプル リクエスト内のゴールデン ファイルを意図的に更新するまで、出力を変更する `bookexport` の変更はテストに失敗します。

## チェックのスクリプト

**継続的インテグレーション** とは、変更がマージされる前に、クLeanなマシン上で提案された変更ごとにプロジェクトのすべてのチェックを実行する方法です。 math3-lean の 1 つのシェル スクリプト `scripts/ci.sh` では、すべてのチェックが順番に実行され、最初の失敗で停​​止します。 GitHub は各プル リクエストでスクリプトを実行し、同じスクリプトがプロジェクトのサーバーで手動で実行されます。 @fig:m3l-ci に手順を示します。

::: figure fig:m3l-ci {fig=f4-m3l-ci width=1.0}
`scripts/ci.sh` のステップを順番に示し、ピンでの 1 回の実行に各ステップにかかった秒数を示し、以前の実行でコンパイルされたファイルを配置します。最初のステップでは、メイン ライブラリとソリューション内のダッシュと、`sorry`、`axiom`、`native_decide` などのエスケープ ハッチのテキストを検索します。公理とインポートのチェックも、失敗する必要があるファイルに対して 1 回実行されるため、壊れたチェックが黙って通過することはありません。
:::

主要なライブラリは `--wfail` でビルドされ、各警告がエラーに変わります。したがって、`sorry` を持つファイルはビルドに失敗し、非推奨の名前を使用するファイルも同様にビルドに失敗します (セクション 11.4)。

最後のステップでは、`book.json` を書き込みます。 @fig:m3l-ci の実行中、`checkaxioms` は 4948 個の宣言をチェックし、スクリプトが書き込んだ `book.json` はハンドブックのコピーとバイト単位で一致しました。そのため、固定されたコミットを持っている人は誰でも、ブックで使用されているファイルを再構築して比較することができます。

::: check chk:m3l-checks
1. A1 の定理は `native_decide` で証明されます。スクリプトのどのステップがそれを拒否しますか?
2. スクリプトが失敗するはずのテスト モジュールで `checkaxioms` を実行するのはなぜですか?
3. なぜ `bookexport` はタイムスタンプを書き込まなければならないのですか?
:::
